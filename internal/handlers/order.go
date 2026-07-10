package handlers

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/models"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/order"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/product"
)

var decimalComma = regexp.MustCompile(`(\d),(\d)`)

// digitLetter — число, слипшееся с единицей: "500г", "200гр", "0.5.кг"
var digitLetter = regexp.MustCompile(`(\d)\.?(\p{L})`)

// rangeAmount — диапазон количества: "200-300"
var rangeAmount = regexp.MustCompile(`^(\d+)-(\d+)$`)

// desiredDateRe — желаемый срок заказа: «до сб», «до пятницы».
// \b не годится: в Go-регулярках это только ASCII-граница, кириллицу не видит.
var desiredDateRe = regexp.MustCompile(`до (сб|вс|пн|вт|ср|чт|пт|суббот[а-яё]*|воскресень[а-яё]*|понедельник[а-яё]*|вторник[а-яё]*|сред[ыу]|четверг[а-яё]*|пятниц[а-яё]*)(\s|$)`)

// wordQuantities — числительные словами: «два маша», «одну ряженку»
var wordQuantities = map[string]float64{
	"один": 1, "одна": 1, "одну": 1, "одно": 1,
	"два": 2, "две": 2,
	"три":    3,
	"четыре": 4,
	"пять":   5,
	"шесть":  6,
	"семь":   7,
	"восемь": 8,
	"девять": 9,
}

// ParsedItem представляет структурированную позицию заказа.
// Строковые поля совпадают с именами в каталоге БД (products, product_types,
// fillers), чтобы хендлер мог найти соответствующие записи по имени.
type ParsedItem struct {
	Product     string // точное имя из products, например "Творог"
	Type        string // точное имя из product_types, "" если не указан
	Filler      string // точное имя из fillers, "" если не указан
	VolumeML    int    // объём в мл (250/450), 0 если не указан
	WeightG     int    // вес в граммах, 0 если не указан
	Quantity    int    // количество, минимум 1
	Comment     string // примечание, например «нестандартный размер - по 400»
	PickupPoint string // точка выдачи/доставки из текста: Спот, Болорс, FishHouse, Ереван

	// Продукту нужен вес/объём, но клиент его не назвал. Парсер дефолты не
	// подставляет: недостающее значение уточняется отдельно, например по
	// прошлым покупкам клиента.
	MissingWeightG  bool
	MissingVolumeML bool
}

// OrderHandler реализует интерфейс app.Handler для обработки заказов
type OrderHandler struct {
	orderRepo   order.OrderRepository
	productRepo product.ProductRepository
}

func NewOrderHandler(orderRepo order.OrderRepository, productRepo product.ProductRepository) *OrderHandler {
	return &OrderHandler{orderRepo: orderRepo, productRepo: productRepo}
}

// HandleMessage парсит сообщение как заказ и сохраняет его в БД
func (h *OrderHandler) HandleMessage(msg app.Message, sender app.Sender) error {
	orderText := strings.TrimSpace(msg.Text)
	if orderText == "" {
		response := app.Message{
			ChatID: msg.ChatID,
			Text:   "Пожалуйста, введите текст заказа.",
		}
		return sender.SendMessage(response)
	}

	phone := strconv.FormatInt(msg.UserID, 10)
	parsedItems := parseOrderItems(orderText)

	var parsedStrings []string
	for _, item := range parsedItems {
		parsedStrings = append(parsedStrings, formatParsedItem(item))
	}

	parsedComment := orderText
	if len(parsedStrings) > 0 {
		parsedComment = fmt.Sprintf("%s\n\n(Оригинал: %s)", strings.Join(parsedStrings, "; "), orderText)
	}

	// Telegram contact должен быть в формате @username
	telegramContact := formatTelegramContact(msg.Username)

	// Определяем имя клиента
	customerName := strings.TrimSpace(fmt.Sprintf("%s %s", msg.FirstName, msg.LastName))
	if customerName == "" {
		if msg.Username != "" {
			customerName = msg.Username
		} else {
			customerName = fmt.Sprintf("Telegram_%d", msg.UserID)
		}
	}

	// Создаем заказ
	newOrder := &models.Order{
		CustomerName:    customerName,
		TelegramContact: telegramContact,
		Phone:           stringPtr(phone),
		Comments:        stringPtr(parsedComment),
		IsClosed:        false,
		IsPaid:          false,
		Status:          "pending",
	}

	// Находим продукты в БД и добавляем их в заказ
	for _, item := range parsedItems {
		foundProduct, err := h.productRepo.FindByName(item.Product)
		if err != nil || foundProduct == nil {
			// Продукт не найден, пропускаем его. В будущем здесь можно добавить логирование.
			continue
		}

		// GORM автоматически сохранит связанные OrderItem при создании Order
		orderItem := models.OrderItem{
			ProductID: foundProduct.ProductID,
			Quantity:  item.Quantity,
		}
		if item.WeightG > 0 {
			weight := item.WeightG
			orderItem.WeightG = &weight
		}
		// TODO: резолвить product_type_id, filler_id, volume_id по item.Type,
		// item.Filler, item.VolumeML — нужны методы репозитория для
		// product_types, fillers и volumes.
		newOrder.Items = append(newOrder.Items, orderItem)
	}

	// Сохраняем в репозиторий
	err := h.orderRepo.Create(newOrder)
	if err != nil {
		response := app.Message{
			ChatID: msg.ChatID,
			Text:   fmt.Sprintf("Ошибка при сохранении заказа: %v", err),
		}
		return sender.SendMessage(response)
	}

	// --- Блок для верификации ---
	// Получаем только что созданный заказ, чтобы убедиться, что позиции сохранились.
	createdOrder, getErr := h.orderRepo.GetByID(newOrder.OrderID)
	if getErr != nil {
		createdOrder = nil // Сбрасываем, чтобы не было паники ниже
	}

	// Отправляем подтверждение
	responseText := fmt.Sprintf("Заказ принят!\nID заказа: %d\nID пользователя: %d\nСтатус: %s", newOrder.OrderID, msg.UserID, newOrder.Status)
	if createdOrder != nil && len(createdOrder.Items) > 0 {
		var itemsText []string
		// TODO: Когда появится ProductRepository, можно будет по ProductID получать названия товаров.
		for _, item := range createdOrder.Items {
			weight := 0
			if item.WeightG != nil {
				weight = *item.WeightG
			}
			itemsText = append(itemsText, fmt.Sprintf("Продукт ID %d (вес: %dг, кол-во: %d)", item.ProductID, weight, item.Quantity))
		}
		responseText += "\n\nСостав заказа:\n- " + strings.Join(itemsText, "\n- ")
	} else if len(parsedStrings) > 0 {
		responseText += fmt.Sprintf("\n\nРаспарсовано (но не сохранено в позиции): %s", strings.Join(parsedStrings, "; "))
	} else {
		responseText += "\n\nНе удалось распарсить товары, сохранён оригинальный текст заказа."
	}

	response := app.Message{
		ChatID: msg.ChatID,
		Text:   responseText,
	}
	return sender.SendMessage(response)
}

func stringPtr(value string) *string {
	return &value
}

// formatParsedItem представляет позицию в человекочитаемом виде для комментария к заказу.
func formatParsedItem(item ParsedItem) string {
	name := item.Product
	if item.Type != "" {
		name += " (" + item.Type + ")"
	}
	if item.Filler != "" {
		name += ", " + item.Filler
	}
	var parts []string
	if item.WeightG > 0 {
		parts = append(parts, fmt.Sprintf("%d г", item.WeightG))
	}
	if item.VolumeML > 0 {
		parts = append(parts, fmt.Sprintf("%d мл", item.VolumeML))
	}
	if item.Quantity > 1 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%d шт", item.Quantity))
	}
	return name + ": " + strings.Join(parts, ", ")
}

func formatTelegramContact(username string) *string {
	if username == "" {
		return nil
	}
	if strings.HasPrefix(username, "@") {
		return stringPtr(username)
	}
	return stringPtr("@" + username)
}

func parseOrderItems(text string) []ParsedItem {
	normalized := strings.ToLower(text)
	normalized = decimalComma.ReplaceAllString(normalized, "$1.$2")
	normalized = strings.ReplaceAll(normalized, "полкило", " 500 г ")
	// Белый список символов: буквы, цифры, точка (десятичные дроби и "шт."),
	// дефис, плюс и запятая. Всё остальное — пунктуация, эмодзи — становится
	// пробелом, переводы строк сохраняются как границы позиций.
	normalized = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\r':
			return '\n'
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return r
		case r == '.' || r == '-' || r == '+' || r == ',':
			return r
		default:
			return ' '
		}
	}, normalized)
	normalized = digitLetter.ReplaceAllString(normalized, "$1 $2")
	// Запятая и плюс — разделители перечисления, отдельные токены. Дефис,
	// примыкающий к пробелу, — мусор («ряженка 1 - 450», «-2 банки»);
	// внутри слова он остаётся («чиа-пудинг», «200-300»).
	normalized = strings.ReplaceAll(normalized, ",", " , ")
	normalized = strings.ReplaceAll(normalized, "+", " + ")
	normalized = strings.ReplaceAll(normalized, " -", " ")
	normalized = strings.ReplaceAll(normalized, "- ", " ")

	type itemKey struct {
		product, ptype, filler string
	}
	totals := map[itemKey]*ParsedItem{}
	order := make([]itemKey, 0, 4)

	// «и того и другого примерно по полкило» — вес, который клиент распределил
	// на все позиции, названные без явного количества.
	distributeAll := strings.Contains(normalized, "того и другого")
	distributedWeightG := 0

	addItem := func(name string, qty float64, unit, comment, raw string) bool {
		match, ok := matchCatalog(name)
		if !ok {
			if distributeAll && (unit == "г" || unit == "кг") {
				grams := int(math.Round(qty))
				if unit == "кг" {
					grams = int(math.Round(qty * 1000))
				}
				if grams > 0 {
					distributedWeightG = grams
				}
			}
			return false
		}
		key := itemKey{match.Product, match.Type, match.Filler}
		item, exists := totals[key]
		if !exists {
			item = &ParsedItem{Product: match.Product, Type: match.Type, Filler: match.Filler}
			totals[key] = item
			order = append(order, key)
		}
		if item.VolumeML == 0 && match.VolumeML > 0 {
			item.VolumeML = match.VolumeML
		}
		volumeProduct := match.Product == "Ряженка" || match.Product == "Йогурт"
		switch unit {
		case "кг":
			item.WeightG += int(math.Round(qty * 1000))
		case "г":
			item.WeightG += int(math.Round(qty))
		case "л":
			assignVolume(item, int(math.Round(qty*1000)), raw)
		case "мл":
			assignVolume(item, int(math.Round(qty)), raw)
		case "шт":
			item.Quantity += int(math.Round(qty))
		default:
			// Число без единицы: дробное («0.5») — килограммы или литры,
			// маленькое целое («1 йогурт») — штуки, большое — граммы,
			// а у объёмных продуктов («ряженка 450») — миллилитры.
			switch {
			case qty != math.Trunc(qty) && qty < 10:
				if volumeProduct {
					assignVolume(item, int(math.Round(qty*1000)), raw)
				} else {
					item.WeightG += int(math.Round(qty * 1000))
				}
			case qty < 10:
				item.Quantity += int(qty)
			default:
				if volumeProduct {
					assignVolume(item, int(math.Round(qty)), raw)
				} else {
					item.WeightG += int(math.Round(qty))
				}
			}
		}
		if comment != "" {
			appendComment(item, comment)
		}
		return true
	}

	itemExists := func(match catalogMatch) bool {
		_, ok := totals[itemKey{match.Product, match.Type, match.Filler}]
		return ok
	}

	// Каждая строка сообщения — как правило, отдельная позиция заказа,
	// поэтому название продукта не ищется на соседних строках.
	scanner := &lineScanner{addItem: addItem, itemExists: itemExists}
	for _, line := range strings.Split(normalized, "\n") {
		scanner.scan(strings.Fields(line))
	}

	pickup := detectPickupPoint(normalized)
	desired := strings.TrimSpace(desiredDateRe.FindString(normalized))
	// «сыра с травками и без (добавок)» — две одинаковые позиции сыра,
	// вариант уходит в комментарий.
	splitHerbs := strings.Contains(normalized, "с травками и без") ||
		strings.Contains(normalized, "с травами и без")

	result := make([]ParsedItem, 0, len(order))
	for _, key := range order {
		item := *totals[key]
		// Весовым продуктам нужен вес, объёмным — объём. Если клиент их не
		// назвал, парсер дефолт не подставляет, а помечает позицию флагом:
		// недостающее значение уточняется отдельно (например, по прошлым
		// покупкам клиента).
		switch item.Product {
		case "Ряженка", "Йогурт", "Молоко":
			if item.VolumeML == 0 && item.Type != "Питьевая (300 мл)" {
				item.MissingVolumeML = true
			}
		case "Дилижанский сыр", "Творог":
			if item.WeightG == 0 {
				if distributedWeightG > 0 {
					item.WeightG = distributedWeightG
				} else {
					item.MissingWeightG = true
				}
			}
		}
		if item.Quantity == 0 {
			item.Quantity = 1
		}
		if pickup != "" {
			item.PickupPoint = pickup
		}
		if desired != "" {
			appendComment(&item, "desired_date = "+desired)
		}
		if splitHerbs && item.Product == "Дилижанский сыр" && item.Comment == "" {
			herbs := item
			herbs.Comment = "с травками"
			plain := item
			plain.Comment = "без добавок"
			result = append(result, herbs, plain)
			continue
		}
		result = append(result, item)
	}
	return result
}

// lineScanner находит в строках позиции заказа. Состояние (последнее
// количество) живёт на всё сообщение: «столько же» может ссылаться на
// предыдущую строку.
type lineScanner struct {
	addItem    func(name string, qty float64, unit, comment, raw string) bool
	itemExists func(match catalogMatch) bool

	lastQty     float64
	lastUnit    string
	lastComment string
	hasLast     bool
}

// scan обрабатывает строку одним проходом слева направо, чтобы порядок позиций
// совпадал с порядком упоминания. Триггеры: количество (число, диапазон,
// числительное словом), единица перед числом, слово размера («большую»),
// слово-контейнер («баночку») и продукт, упомянутый вообще без количества.
func (s *lineScanner) scan(tokens []string) {
	consumed := make([]bool, len(tokens))
	anyConsumed := func(from, to int) bool {
		for j := from; j <= to; j++ {
			if j >= 0 && j < len(tokens) && consumed[j] {
				return true
			}
		}
		return false
	}
	markRange := func(from, to int) {
		for j := from; j <= to; j++ {
			if j >= 0 && j < len(tokens) {
				consumed[j] = true
			}
		}
	}
	rememberAmount := func(qty float64, unit, comment string) {
		s.lastQty, s.lastUnit, s.lastComment, s.hasLast = qty, unit, comment, true
	}

	// После «если» идёт условная часть («если не будет топл, то дили сыр») —
	// упоминания продуктов без количества там не являются позициями.
	seenConditional := false

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		if tok == "если" {
			seenConditional = true
		}

		// «столько же» — повторить последнее количество для нового продукта.
		if tok == "столько" && i+1 < len(tokens) && tokens[i+1] == "же" && s.hasLast {
			product, from, to := collectProduct(tokens, i+2)
			markRange(i, i+1)
			if s.addItem(product, s.lastQty, s.lastUnit, s.lastComment, "") {
				markRange(from, to)
			}
			i++
			continue
		}

		if qty, comment, ok := parseAmount(tok); ok {
			qtyFrom := i
			unit := ""
			if i+1 < len(tokens) && isUnit(tokens[i+1]) {
				unit = normalizeUnit(tokens[i+1])
				i++
			}
			raw := rawAmount(tok, prevToken(tokens, qtyFrom-1))

			product, from, to := collectProduct(tokens, i+1)
			if !catalogMatches(product) {
				if p, pf, pt := collectProductBackward(tokens, qtyFrom-1); catalogMatches(p) {
					product, from, to = p, pf, pt
				}
			}
			markRange(qtyFrom, i)
			if s.addItem(product, qty, unit, comment, raw) {
				markRange(from, to)
				rememberAmount(qty, unit, comment)
			}
			continue
		}

		if isUnit(tok) && i+1 < len(tokens) {
			if qty, comment, ok := parseAmount(tokens[i+1]); ok {
				unit := normalizeUnit(tok)
				raw := rawAmount(tokens[i+1], "")
				product, from, to := collectProductBackward(tokens, i-1)
				if !catalogMatches(product) {
					if p, pf, pt := collectProduct(tokens, i+2); catalogMatches(p) {
						product, from, to = p, pf, pt
					}
				}
				markRange(i, i+1)
				if s.addItem(product, qty, unit, comment, raw) {
					markRange(from, to)
					rememberAmount(qty, unit, comment)
				}
				i++
				continue
			}
		}

		if consumed[i] {
			continue
		}

		// Продукт без числа, заказанный словом размера: одна штука, объём из
		// слова размера — только для продуктов с объёмом из меню. Если сразу
		// за размером идёт число («большую 2 банки»), количеством займётся
		// числовая ветка.
		if isSizeWord(tok) {
			if i+1 < len(tokens) && (isNumericToken(tokens[i+1]) ||
				(isUnit(tokens[i+1]) && i+2 < len(tokens) && isNumericToken(tokens[i+2]))) {
				continue
			}
			name, from, to := collectProductBackward(tokens, i-1)
			if name == "" || anyConsumed(from, to) || !sizedVolumeMatch(name, tok) {
				name, from, to = collectProduct(tokens, i+1)
				if name == "" || anyConsumed(from, to) || !sizedVolumeMatch(name, tok) {
					continue
				}
			}
			if s.addItem(name+" "+tok, 1, "шт", "", "") {
				markRange(from, to)
				consumed[i] = true
			}
			continue
		}

		// Слово-контейнер: одна штука любого продукта каталога.
		if isContainerWord(tok) {
			name, from, to := collectProduct(tokens, i+1)
			if name == "" || anyConsumed(from, to) || !catalogMatches(name) {
				name, from, to = collectProductBackward(tokens, i-1)
				if name == "" || anyConsumed(from, to) || !catalogMatches(name) {
					continue
				}
			}
			if s.addItem(name, 1, "шт", "", "") {
				markRange(from, to)
				consumed[i] = true
			}
			continue
		}

		// Продукт, упомянутый вообще без количества, — одна штука
		// (недостающий вес/объём parseOrderItems пометит флагом Missing*).
		if match, ok := matchCatalog(strings.TrimSuffix(tok, ".")); ok {
			if seenConditional {
				continue
			}
			// Токен сразу после уже использованного слова — хвост собранного
			// названия («…из топленого молока»), а не новый продукт.
			if i > 0 && consumed[i-1] {
				continue
			}
			// Повторное упоминание уже заказанной позиции — болтовня,
			// а не вторая позиция.
			if s.itemExists(match) {
				continue
			}
			nameB, fromB, toB := collectProductBackward(tokens, i-1)
			if nameB != "" && anyConsumed(fromB, toB) {
				nameB = ""
			}
			nameF, fromF, toF := collectProduct(tokens, i+1)
			if nameF != "" && anyConsumed(fromF, toF) {
				nameF = ""
			}
			// Если сразу за названием идёт число («дилисыр 300») —
			// количеством займётся числовая ветка, когда дойдёт до него.
			next := i + 1
			if nameF != "" {
				next = toF + 1
			}
			if next < len(tokens) {
				if isNumericToken(tokens[next]) {
					continue
				}
				if isUnit(tokens[next]) && next+1 < len(tokens) && isNumericToken(tokens[next+1]) {
					continue
				}
			}
			// Предлог «на» перед фразой — уточнение другого продукта
			// («сыр на коровье молоке»), а не самостоятельная позиция.
			startIdx := i
			if nameB != "" {
				startIdx = fromB
			}
			if startIdx > 0 && tokens[startIdx-1] == "на" {
				continue
			}
			name := strings.Join(strings.Fields(nameB+" "+tok+" "+nameF), " ")
			// «ряженку тоже большую» — слово размера через связку относится
			// к этому объёмному продукту.
			sizeIdx := -1
			if match.Product == "Ряженка" || match.Product == "Йогурт" {
				j := next
				for j < len(tokens) && (tokens[j] == "тоже" || tokens[j] == "также") {
					j++
				}
				if j < len(tokens) && !consumed[j] && isSizeWord(tokens[j]) {
					name += " " + tokens[j]
					sizeIdx = j
				}
			}
			if s.addItem(name, 1, "шт", "", "") {
				if nameB != "" {
					markRange(fromB, toB)
				}
				if nameF != "" {
					markRange(fromF, toF)
				}
				if sizeIdx >= 0 {
					consumed[sizeIdx] = true
				}
				consumed[i] = true
			}
		}
	}
}

func prevToken(tokens []string, i int) string {
	if i >= 0 && i < len(tokens) {
		return tokens[i]
	}
	return ""
}

func catalogMatches(name string) bool {
	_, ok := matchCatalog(name)
	return ok
}

// isContainerWord — слова-контейнеры («баночку», «банку»): заказ одной штуки
// продукта без явного числа.
func isContainerWord(token string) bool {
	t := strings.TrimSuffix(strings.TrimSpace(token), ".")
	return strings.HasPrefix(t, "баноч") || strings.HasPrefix(t, "банк")
}

// sizedVolumeMatch — истинно, если название вместе со словом размера
// распознаётся как продукт с объёмом из меню.
func sizedVolumeMatch(name, sizeWord string) bool {
	match, ok := matchCatalog(name + " " + sizeWord)
	return ok && match.VolumeML > 0
}

func isSizeWord(token string) bool {
	t := strings.TrimSuffix(strings.TrimSpace(token), ".")
	return strings.HasPrefix(t, "больш") || strings.HasPrefix(t, "маленьк") ||
		t == "бол" || t == "мал"
}

// catalogMatch — распознанная позиция каталога: имена в точности как в БД.
type catalogMatch struct {
	Product  string
	Type     string
	Filler   string
	VolumeML int // объём из слов "большой"/"маленький", 0 если не указан
}

// matchCatalog сопоставляет свободный текст названия с каталогом продуктов.
// Возвращает false, если текст не похож ни на один известный продукт —
// такие фрагменты не попадают в заказ.
func matchCatalog(value string) (catalogMatch, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return catalogMatch{}, false
	}
	has := func(s string) bool { return strings.Contains(value, s) }
	hasWord := func(words ...string) bool {
		for _, tok := range strings.Fields(value) {
			for _, w := range words {
				if tok == w {
					return true
				}
			}
		}
		return false
	}

	// Типы по умолчанию, когда клиент не уточняет: творог — «Рассыпчатый»,
	// ряженка — «Классическая», йогурт — «Классический (без наполнителя)»,
	// дилижанский сыр — «Из коровьего молока».
	var match catalogMatch
	switch {
	case has("рассыпч"):
		match = catalogMatch{Product: "Творог", Type: "Рассыпчатый"}
	case has("коз") && !has("молок"): // «козий сыр», «козьего на пробу»; «козье молоко» — не сюда
		match = catalogMatch{Product: "Дилижанский сыр", Type: "Из козьего молока"}
	case has("дилис") || has("дилиш") || has("дилижан"):
		match = catalogMatch{Product: "Дилижанский сыр", Type: "Из коровьего молока"}
	case (has("творог") || has("пластов") || has("плостов")) && (has("топлен") || has("топлён")):
		match = catalogMatch{Product: "Творог", Type: "Пластовой из топленого молока"}
	case has("пластов") || has("плостов"): // «пластовый творог», просто «пластового», опечатка «плостовой»
		match = catalogMatch{Product: "Творог", Type: "Пластовой"}
	case has("творог"):
		match = catalogMatch{Product: "Творог", Type: "Рассыпчатый"}
	case has("сыр") && !has("сырник"):
		match = catalogMatch{Product: "Дилижанский сыр", Type: "Из коровьего молока"}
	case has("масл"):
		match = catalogMatch{Product: "Масло топлёное"}
	case has("молок") && (has("топлен") || has("топлён")):
		match = catalogMatch{Product: "Молоко", Type: "Топленое коровье"}
	case has("молок") && has("коз"):
		match = catalogMatch{Product: "Молоко", Type: "Козье"}
	case has("молок"):
		match = catalogMatch{Product: "Молоко", Type: "Коровье"}
	case has("кефир"):
		match = catalogMatch{Product: "Кефир"}
	case has("ряжен") && has("питьев"):
		match = catalogMatch{Product: "Ряженка", Type: "Питьевая (300 мл)"}
	case has("ряжен"):
		match = catalogMatch{Product: "Ряженка", Type: "Классическая"}
	case has("чиа"):
		match = catalogMatch{Product: "Чиа-пудинг"}
	// Наполнители бывают только у йогурта, поэтому «5 маленьких с клубникой»
	// без названия продукта — это йогурт с наполнителем.
	case has("клубник"):
		match = catalogMatch{Product: "Йогурт", Type: "С наполнителем", Filler: "Клубника"}
	case has("абрикос"):
		match = catalogMatch{Product: "Йогурт", Type: "С наполнителем", Filler: "Абрикос"}
	case has("инжир"):
		match = catalogMatch{Product: "Йогурт", Type: "С наполнителем", Filler: "Инжир"}
	case has("йогурт"):
		match = catalogMatch{Product: "Йогурт", Type: "Классический (без наполнителя)"}
	case hasWord("маш", "маша", "маши", "машу"):
		match = catalogMatch{Product: "Маш пророщенный"}
	default:
		return catalogMatch{}, false
	}

	// "большой"/"маленький" (и сокращения «бол»/«мал») задают объём банки —
	// только для продуктов, которые продаются в объёмах из таблицы volumes.
	if match.Product == "Йогурт" || match.Product == "Ряженка" {
		switch {
		case has("больш") || hasWord("бол"):
			match.VolumeML = 450
		case has("маленьк") || hasWord("мал"):
			match.VolumeML = 250
		}
	}
	return match, true
}

func parseQuantity(token string) (float64, bool) {
	token = strings.TrimSpace(strings.ReplaceAll(token, ",", "."))
	if token == "" {
		return 0, false
	}
	if qty, ok := wordQuantities[token]; ok {
		return qty, true
	}
	trimmed := strings.TrimSuffix(token, ".")
	hadTrailingDot := trimmed != token
	if trimmed == "" || strings.Count(trimmed, ".") > 1 ||
		strings.HasPrefix(trimmed, ".") || strings.HasSuffix(trimmed, ".") {
		return 0, false
	}
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || value < 0 {
		return 0, false
	}
	// «1.», «3.» — нумерация списка, не количество; «0.5.» — опечатка в дробном весе.
	if hadTrailingDot && value == math.Trunc(value) {
		return 0, false
	}
	return value, true
}

// parseAmount распознаёт количество: число, числительное словом или диапазон
// («200-300» — берётся верхняя граница, сам диапазон уходит в комментарий).
func parseAmount(token string) (float64, string, bool) {
	t := strings.TrimSuffix(strings.TrimSpace(token), ".")
	if m := rangeAmount.FindStringSubmatch(t); m != nil {
		if upper, err := strconv.ParseFloat(m[2], 64); err == nil {
			return upper, "просили " + m[1] + "-" + m[2], true
		}
	}
	qty, ok := parseQuantity(token)
	return qty, "", ok
}

// rawAmount — как клиент написал количество; нужен для комментария о
// нестандартном объёме: «0.5» → «0,5», а «по 400» сохраняет предлог.
func rawAmount(token, prev string) string {
	raw := strings.ReplaceAll(strings.TrimSuffix(token, "."), ".", ",")
	if prev == "по" {
		return "по " + raw
	}
	return raw
}

// isNumericToken — токен выглядит числом, диапазоном или числительным;
// такие токены не входят в названия продуктов. Нумерация списков («1.») —
// тоже числовая.
func isNumericToken(token string) bool {
	t := strings.TrimSuffix(strings.TrimSpace(token), ".")
	if t == "" {
		return false
	}
	if rangeAmount.MatchString(t) {
		return true
	}
	if _, ok := wordQuantities[t]; ok {
		return true
	}
	_, err := strconv.ParseFloat(strings.ReplaceAll(t, ",", "."), 64)
	return err == nil
}

// assignVolume выставляет объём позиции; нестандартный объём приводится к
// ближайшему из меню (250/450) с пометкой в комментарии.
func assignVolume(item *ParsedItem, ml int, raw string) {
	if ml == 250 || ml == 450 {
		item.VolumeML = ml
		return
	}
	if ml >= 350 {
		item.VolumeML = 450
	} else {
		item.VolumeML = 250
	}
	if raw != "" {
		appendComment(item, "нестандартный размер - "+raw)
	}
}

func appendComment(item *ParsedItem, comment string) {
	if item.Comment == "" {
		item.Comment = comment
		return
	}
	if !strings.Contains(item.Comment, comment) {
		item.Comment += "; " + comment
	}
}

// detectPickupPoint находит в тексте упоминание точки выдачи или доставки.
func detectPickupPoint(normalized string) string {
	has := func(s string) bool { return strings.Contains(normalized, s) }
	switch {
	case has("ереван"):
		return "Ереван"
	case has("спот") || has("spot"):
		return "Спот"
	case has("болорс") || has("bolors") || has("together"):
		return "Болорс"
	case has("фишхаус") || has("fishhouse") || has("fish house") || hasField(normalized, "фх"):
		return "FishHouse"
	default:
		return ""
	}
}

func hasField(text, word string) bool {
	for _, tok := range strings.Fields(text) {
		if tok == word {
			return true
		}
	}
	return false
}

// collectProduct собирает название продукта вперёд начиная со start.
// Возвращает название и диапазон использованных токенов [from, to];
// при пустом названии from > to.
func collectProduct(tokens []string, start int) (string, int, int) {
	parts := make([]string, 0, 5)
	last := start - 1
	for i := start; i < len(tokens); i++ {
		t := strings.TrimSpace(tokens[i])
		t = strings.TrimSuffix(t, ".")
		// «с клубникой» — наполнитель входит в название, «с» пропускаем.
		if t == "с" && i+1 < len(tokens) && isFillerFlavor(tokens[i+1]) {
			continue
		}
		if t == "" || t == "," || t == "+" || isGreeting(t) || isFiller(t) || isUnit(t) || isNumericToken(t) {
			break
		}
		parts = append(parts, t)
		last = i
		if len(parts) >= 4 {
			break
		}
	}
	return cleanProductName(strings.Join(parts, " ")), start, last
}

// isFillerFlavor — слово-наполнитель из каталога fillers.
func isFillerFlavor(token string) bool {
	t := strings.TrimSuffix(strings.TrimSpace(token), ".")
	return strings.HasPrefix(t, "клубник") || strings.HasPrefix(t, "абрикос") || strings.HasPrefix(t, "инжир")
}

// collectProductBackward собирает название продукта назад начиная со start.
// Возвращает название и диапазон использованных токенов [from, to];
// при пустом названии from > to.
func collectProductBackward(tokens []string, start int) (string, int, int) {
	parts := make([]string, 0, 5)
	first, last := start+1, start
	for i := start; i >= 0; i-- {
		t := strings.TrimSpace(tokens[i])
		t = strings.TrimSuffix(t, ".")
		if t == "" || isUnit(t) || isGreeting(t) {
			break
		}
		if isNumericToken(t) {
			continue
		}
		if t == "," || t == "+" || isFiller(t) {
			// Если мы уже нашли часть названия продукта, то разделитель или
			// слово-связка означает переход к другому товару — остановиться.
			if len(parts) > 0 {
				break
			}
			continue
		}
		parts = append([]string{t}, parts...)
		if len(parts) == 1 {
			last = i
		}
		first = i
		if len(parts) >= 4 {
			break
		}
	}
	return cleanProductName(strings.Join(parts, " ")), first, last
}

func isUnit(token string) bool {
	switch strings.TrimSpace(token) {
	case "кг", "кг.", "г", "гр", "грам", "грамм", "грамма", "граммов", "мл", "л", "шт", "шт.", "штуки",
		"б", "банка", "банки", "банку", "баночка", "баночки", "баночку":
		return true
	default:
		return false
	}
}

func normalizeUnit(unit string) string {
	switch strings.TrimSpace(unit) {
	case "кг", "кг.":
		return "кг"
	case "г", "гр", "грам", "грамм", "грамма", "граммов":
		return "г"
	case "мл", "л":
		return unit
	case "шт", "шт.", "штуки", "б", "банка", "банки", "банку", "баночка", "баночки", "баночку":
		return "шт"
	default:
		return unit
	}
}

func isFiller(token string) bool {
	switch strings.TrimSpace(token) {
	case "и", "с", "в", "на", "по", "для", "нам", "мне", "плиз", "пожалуйста", "можно", "как", "обычно", "тоже", "также", "а", "пробу":
		return true
	default:
		return false
	}
}

func isGreeting(token string) bool {
	t := strings.TrimSuffix(strings.TrimSpace(token), ".")
	switch t {
	case "привет", "здравствуйте", "добрый", "день", "вечер", "утро", "женя", "евгения", "здрасти", "приветик":
		return true
	default:
		return false
	}
}

func cleanProductName(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "- ")
	// Слова "большой"/"маленький" не срезаем: по ним matchCatalog определяет объём.
	for _, prefix := range []string{"нам ", "мне ", "по ", "пожалуйста ", "плиз ", "можно ", "как ", "обычно "} {
		value = strings.TrimPrefix(value, prefix)
	}
	return strings.TrimSpace(value)
}

// // Теперь обработчик хранит внутри себя зависимости
// type EchoHandler struct {
// 	logger *log.Logger
// 	repo   UserRepository
// }

// // В конструктор мы передаем эти зависимости
// func NewEchoHandler(logger *log.Logger, repo UserRepository) *EchoHandler {
// 	return &EchoHandler{
// 		logger: logger,
// 		repo:   repo,
// 	}
// }

// func (h *EchoHandler) HandleMessage(msg app.Message, sender app.Sender) error {
// 	// Теперь мы можем использовать базу данных и логгер прямо в обработчике
// 	h.logger.Printf("Получено сообщение: %s", msg.Text)
// 	h.repo.SaveUser(msg.ChatID)

// 	response := app.Message{
// 		ChatID: msg.ChatID,
// 		Text:   "Эхо-ответ: " + msg.Text,
// 	}
// 	return sender.SendMessage(response)
// }
