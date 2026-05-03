package handlers

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"02_yo_good/02_tgbot_interfaces/internal/app"
	"02_yo_good/02_tgbot_interfaces/internal/models"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/order"
	"02_yo_good/02_tgbot_interfaces/internal/repositories/client/product"
)

var decimalComma = regexp.MustCompile(`(\d),(\d)`)

// ParsedItem представляет структурированную позицию заказа
type ParsedItem struct {
	Amount  float64
	Unit    string
	Product string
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
		if item.Amount == float64(int64(item.Amount)) {
			parsedStrings = append(parsedStrings, fmt.Sprintf("%d %s %s", int(item.Amount), item.Unit, item.Product))
		} else {
			parsedStrings = append(parsedStrings, fmt.Sprintf("%.0f %s %s", item.Amount, item.Unit, item.Product))
		}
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
		if err != nil {
			// Продукт не найден, пропускаем его. В будущем здесь можно добавить логирование.
			continue
		}

		// GORM автоматически сохранит связанные OrderItem при создании Order
		if foundProduct != nil {
			weight := int(item.Amount)
			newOrder.Items = append(newOrder.Items, models.OrderItem{
				ProductID: foundProduct.ProductID,
				Quantity:  1, // По умолчанию 1, т.к. парсер агрегирует вес
				WeightG:   &weight,
			})
		}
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
			itemsText = append(itemsText, fmt.Sprintf("Продукт ID %d (вес: %dг)", item.ProductID, *item.WeightG))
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
	for _, r := range []string{"\r", "\n", ";", "?", "!", "—", "(", ")", "❤️", "😊", "👋🏼"} {
		normalized = strings.ReplaceAll(normalized, r, " ")
	}
	normalized = strings.ReplaceAll(normalized, ",", " ")
	tokens := strings.Fields(normalized)
	if len(tokens) == 0 {
		return nil
	}

	total := map[string]float64{}
	order := make([]string, 0, len(tokens))

	for i := 0; i < len(tokens); i++ {
		if qty, ok := parseQuantity(tokens[i]); ok {
			unit := "г"
			if i+1 < len(tokens) && isUnit(tokens[i+1]) {
				unit = normalizeUnit(tokens[i+1])
				i++
			}
			amount := qty
			if unit == "кг" {
				amount *= 1000
			}

			product := collectProduct(tokens, i+1)
			if product == "" {
				product = collectProductBackward(tokens, i-1)
			}
			product = normalizeProductName(product)
			if product == "" {
				continue
			}
			if _, exists := total[product]; !exists {
				order = append(order, product)
			}
			total[product] += amount
			continue
		}

		if isUnit(tokens[i]) && i+1 < len(tokens) {
			unit := normalizeUnit(tokens[i])
			if qty, ok := parseQuantity(tokens[i+1]); ok {
				amount := qty
				if unit == "кг" {
					amount *= 1000
				}
				product := collectProductBackward(tokens, i-1)
				if product == "" {
					product = collectProduct(tokens, i+2)
				}
				product = normalizeProductName(product)
				if product == "" {
					i++
					continue
				}
				if _, exists := total[product]; !exists {
					order = append(order, product)
				}
				total[product] += amount
				i++
			}
		}
	}

	result := make([]ParsedItem, 0, len(order))
	for _, product := range order {
		amount := total[product]
		result = append(result, ParsedItem{
			Amount:  amount,
			Unit:    "грамм",
			Product: product,
		})
	}
	return result
}

func parseQuantity(token string) (float64, bool) {
	token = strings.TrimSpace(strings.ReplaceAll(token, ",", "."))
	if token == "" {
		return 0, false
	}
	if strings.Count(token, ".") > 1 {
		return 0, false
	}
	if strings.HasPrefix(token, ".") || strings.HasSuffix(token, ".") {
		return 0, false
	}
	value, err := strconv.ParseFloat(token, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func collectProduct(tokens []string, start int) string {
	parts := make([]string, 0, 5)
	for i := start; i < len(tokens); i++ {
		t := strings.TrimSpace(tokens[i])
		t = strings.TrimSuffix(t, ".")
		if t == "" || isGreeting(t) || isFiller(t) || isUnit(t) {
			break
		}
		if _, ok := parseQuantity(t); ok {
			break
		}
		parts = append(parts, t)
		if len(parts) >= 4 {
			break
		}
	}
	return cleanProductName(strings.Join(parts, " "))
}

func collectProductBackward(tokens []string, start int) string {
	parts := make([]string, 0, 5)
	for i := start; i >= 0; i-- {
		t := strings.TrimSpace(tokens[i])
		t = strings.TrimSuffix(t, ".")
		if t == "" || isUnit(t) || isGreeting(t) {
			break
		}
		if _, ok := parseQuantity(t); ok {
			continue
		}
		if isFiller(t) {
			// Если мы уже нашли часть названия продукта, то слово-связка (например, "и")
			// означает, что мы перешли к другому товару, нужно остановиться.
			if len(parts) > 0 {
				break
			}
			continue
		}
		parts = append([]string{t}, parts...)
		if len(parts) >= 4 {
			break
		}
	}
	return cleanProductName(strings.Join(parts, " "))
}

func normalizeProductName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	value = strings.Trim(value, "- ")
	for _, prefix := range []string{"нам", "мне", "по", "пожалуйста", "плиз", "можно", "как", "обычно", "большую", "маленькую", "большой", "маленький"} {
		if strings.HasPrefix(value, prefix+" ") {
			value = strings.TrimPrefix(value, prefix+" ")
		}
	}
	if strings.Contains(value, "дилис") || strings.Contains(value, "дилиш") || strings.Contains(value, "дилижан") {
		return "сыр дилижанский"
	}
	if strings.Contains(value, "рассыпч") && strings.Contains(value, "творог") {
		return "рассыпчатого творога"
	}
	if strings.Contains(value, "творог") {
		return "творог"
	}
	if strings.Contains(value, "сыр") && !strings.Contains(value, "сырник") {
		return "сыр дилижанский"
	}
	if strings.Contains(value, "ряжен") {
		return "ряженка"
	}
	if strings.Contains(value, "йогурт") {
		return "йогурт"
	}
	return strings.TrimSpace(value)
}

func isUnit(token string) bool {
	switch strings.TrimSpace(token) {
	case "кг", "кг.", "г", "гр", "грамм", "грамма", "граммов", "мл", "л", "шт", "шт.", "штуки":
		return true
	default:
		return false
	}
}

func normalizeUnit(unit string) string {
	switch strings.TrimSpace(unit) {
	case "кг", "кг.":
		return "кг"
	case "г", "гр", "грамм", "грамма", "граммов":
		return "г"
	case "мл", "л":
		return unit
	case "шт", "шт.", "штуки":
		return "шт"
	default:
		return unit
	}
}

func isFiller(token string) bool {
	switch strings.TrimSpace(token) {
	case "и", "с", "в", "на", "по", "для", "нам", "мне", "плиз", "пожалуйста", "можно", "как", "обычно", "тоже", "также", "а":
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
	for _, prefix := range []string{"нам ", "мне ", "по ", "пожалуйста ", "плиз ", "можно ", "как ", "обычно ", "большую ", "маленькую ", "большой ", "маленький "} {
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
