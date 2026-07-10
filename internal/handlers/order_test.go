package handlers

import (
	"reflect"
	"testing"
)

func TestParseOrderItemsAggregationAndNormalization(t *testing.T) {
	input := "Женя привет! 1,5 кг рассыпчатого творога и 500 г дилисыр"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// большой / маленький → объём из меню; пластовый творог как отдельный тип
func TestParse1518(t *testing.T) {
	input := "Привет) \n1 йогурт большой\n1 ряженка большая \n1 творог пластовый 500 грамм"
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «сыра» распознаётся как дилижанский; «пластового творога грамм 450» — единица перед числом
func TestParse1022(t *testing.T) {
	input := "Женя, привет.  Мне 450 грамм сыра, как обычно. И пластового творога грамм 450"
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 450, Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 450, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// продукт перед количеством («Творог рассыпчатый 1 кг»); каждая строка — отдельная позиция,
// название не ищется на соседней строке
func TestParse1175(t *testing.T) {
	input := "Творог рассыпчатый 1 кг\nРяженка 250 мл"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1000, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 250, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// 1 кг творога рассыпчатого — слово «рассыпчатого» после существительного
func TestParse1321(t *testing.T) {
	input := "Женя, привет! Надеюсь, ещё не слишком поздно. 1 кг творога рассыпчатого, пожалуйста❤️"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1000, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// дробный вес через запятую + «гр» как единица
func TestParse1358(t *testing.T) {
	input := "Женя, привет! 1,5 кг рассыпчатого творога 500 гр дилисыра, пожалуйста!"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// без явного числа, только модификатор «большой/большую»
func TestParse1360(t *testing.T) {
	input := "Нам пожалуйста йогурт большой и ряженку тоже большую"
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// количество × фиксированный объём из меню («2 ряженки маленькие» = 2 шт по 250 мл)
func TestParse1372(t *testing.T) {
	input := "привет! хочу заказать 2 ряженки маленькие и 500 гр рассыпчатого творога, если возможнл"
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 250, Quantity: 2},
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// два продукта по весу + «баночку топлёного масла» — одна штука без числа
func TestParse1414(t *testing.T) {
	input := "Женя, привет! 1 кг рассыпчатого творога 500 гр дилисыра и баночку топлёного масла, пожалуйста!"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1000, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
		{Product: "Масло топлёное", Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// эмодзи 🙏🏼 не должно попасть в название продукта
func TestParse1486(t *testing.T) {
	input := "Женя можно творог 300 грамм 🙏🏼"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 300, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «грам» с опечаткой — единица веса; «два маша» — числительное словом
func TestPost1517(t *testing.T) {
	input := `Пластового творога обычного 400 грам и два маша 🙏🏼`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 400, Quantity: 1},
		{Product: "Маш пророщенный", Quantity: 2},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// вес «(500г)» — число слиплось с единицей; строки без числа со словом размера
func TestPost1514(t *testing.T) {
	input := `Привет, можно мне
пластовой творог (500г)
большую ряженку
и большой йогурт?`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «Два кефира» — числительное словом; «козий сыр» без количества — вес не указан
func TestPost1479(t *testing.T) {
	input := `Два кефира и козий сыр плиз 🙏🏼`
	expected := []ParsedItem{
		{Product: "Кефир", Quantity: 2},
		{Product: "Дилижанский сыр", Type: "Из козьего молока", Quantity: 1, MissingWeightG: true},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// сыр по весу + «две баночки кефира» — числительное словом, баночки = штуки
func TestPost1477(t *testing.T) {
	input := `Доброе утро!Можно мне сыр 290 грамм и две баночки кефира😊`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 290, Quantity: 1},
		{Product: "Кефир", Quantity: 2},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// вопрос о составе продукта, не заказ — позиций нет
func TestPost1472(t *testing.T) {
	input := `Женя, а пудинг с сахаром?`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// два типа творога — отдельные позиции, не агрегируются; большая ряженка без числа
func TestPost1468(t *testing.T) {
	input := `Привет, можно мне
творог пластовой (500 г)
творог из топленого молока (300 г)
большую ряженку?`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «1 кефир» — штука; «+» не должен попасть в название; творог по кг
func TestPost1467(t *testing.T) {
	input := `Женя, привет

Мне 1 кефир + 1 кг творога`
	expected := []ParsedItem{
		{Product: "Кефир", Quantity: 1},
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1000, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «2 больших йогурта» — количество × объём; «кефир» без числа = 1 шт
func TestPost1466(t *testing.T) {
	input := `Жена, мне 2 больших йогурта и кефир, пожалуйста! ❤`
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 2},
		{Product: "Кефир", Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// список «продукт число» по строкам; «Ряженка 1 - 450» = 1 шт объёмом 450 мл
func TestPost1465(t *testing.T) {
	input := `Ура:)
Кефир 1
Ряженка 1 - 450
Дилижанский сыр 200 гр
Творог пластовой 200 гр`
	expected := []ParsedItem{
		{Product: "Кефир", Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 200, Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 200, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «один кефир» — числительное словом; пластовой творог по весу
func TestPost1463(t *testing.T) {
	input := `Привет
Мне один кефир и пластовой творог 500 грамм пожалуйста`
	expected := []ParsedItem{
		{Product: "Кефир", Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// вопрос о получении заказа, продуктов нет — позиций нет
func TestPost1470(t *testing.T) {
	input := `Доброе утро! Подскажите, где можно забрать заказ?`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// список по строкам: чиа-пудинги штуками, козий сыр по весу, большая ряженка,
// творог из топлёного молока; вопрос про понедельник позиций не даёт
func TestPost1454(t *testing.T) {
	input := `Добрый день!
2 чиа пуддинга
100 гр козьего сыра
1 большая ряженка
300 гр творога из топленого молока

Смогу забрать только в следующий понедельник, это ок?`
	expected := []ParsedItem{
		{Product: "Чиа-пудинг", Quantity: 2},
		{Product: "Дилижанский сыр", Type: "Из козьего молока", WeightG: 100, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// большой йогурт без числа = 1 шт объёмом 450
func TestPost1441(t *testing.T) {
	input := `большой йогурт, спасибо)`
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// простой заказ по весу
func TestPost1437(t *testing.T) {
	input := `Женя, привет

1 кг рассыпчатого творога плз`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1000, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// два типа творога по строкам, «можно и побольше» игнорируется;
// ряженка большая и йогурт маленький без чисел
func TestPost1435(t *testing.T) {
	input := `привет, можно мне
творог пластовой (500г)
творог из топленого молока (300 г, можно и побольше)
ряженку большую
йогурт маленький ?`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 250, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «полкило» = 500 г
func TestPost1433(t *testing.T) {
	input := `День добрый! Нам полкило дилисыра, большую ряженку и полкило рассыпчатого творога 🤩`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// условный заказ («если будет доставка») — позиции берём; «0.5» без единицы = 500 г;
// альтернатива в скобках («если не будет, то дили сыр») отдельной позицией не становится;
// упоминание доставки в Ереван → PickupPoint у позиций заказа
func TestPost1432(t *testing.T) {
	input := `Женя, привет! Если будет доставка в Ереван, то 2 бол ряженки, 0.5 козьего сыра (если не будет, то дили сыр), 0.5 творога из топлёного молок .`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 2, PickupPoint: "Ереван"},
		{Product: "Дилижанский сыр", Type: "Из козьего молока", WeightG: 500, Quantity: 1, PickupPoint: "Ереван"},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 500, Quantity: 1, PickupPoint: "Ереван"},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// маш без количества = 1 шт; большой йогурт = 450
func TestPost1431(t *testing.T) {
	input := `Привет, Женя!
Мне маш и большой йогурт, пожалуйста`
	expected := []ParsedItem{
		{Product: "Маш пророщенный", Quantity: 1},
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// перечисление без чисел: у сыра и творога вес не указан, ряженка маленькая
func TestPost1430(t *testing.T) {
	input := `Женя Джан!
Дилисыр, пластовый творог + маленькую ряженку!❤️`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", Quantity: 1, MissingWeightG: true},
		{Product: "Творог", Type: "Пластовой", Quantity: 1, MissingWeightG: true},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 250, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «из топлёного 0.5» = 500 г; «большую -2 банки» = 2 шт по 450; козий сыр — вес не указан
func TestPost1424(t *testing.T) {
	input := `Мне пожалуйста творог пластовый из топлёного 0.5, ряженку большую -2 банки, сыр козий`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 500, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 2},
		{Product: "Дилижанский сыр", Type: "Из козьего молока", Quantity: 1, MissingWeightG: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «одну» — числительное словом; маш без количества = 1 шт
func TestPost1423(t *testing.T) {
	input := `Привет
Одну большую ряженку и маш пожалуйста`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Маш пророщенный", Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «0.5» = 500 г; «пластового из топлёного молока» без слова «творог» — это творог;
// «2б ряженки по 400» — объёма 400 в меню нет: ближайший из меню + Comment
func TestPost1422(t *testing.T) {
	input := `0.5 дили сыра, 0.5 пластового из топлёного молока, 2б ряженки по 400`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 500, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 2, Comment: "нестандартный размер - по 400"},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// заказ с дедлайном «до сб»: продукты без количеств — вес/объём не указаны;
// срок — в Comment (в orders есть desired_date — позже решить, как заполнять)
func TestPost1420(t *testing.T) {
	input := `Женя, а можно до сб успеть с сыром, ряженкой и творогом?`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", Quantity: 1, Comment: "desired_date = до сб", MissingWeightG: true},
		{Product: "Ряженка", Type: "Классическая", Quantity: 1, Comment: "desired_date = до сб", MissingVolumeML: true},
		{Product: "Творог", Type: "Рассыпчатый", Quantity: 1, Comment: "desired_date = до сб", MissingWeightG: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// два типа творога по строкам («300г» слитно), большая ряженка без числа
func TestPost1418(t *testing.T) {
	input := `Привет, можно мне
пластовой творог (500 г)
творог из топленого молока (300г)
большую ряженку?`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «и того и другого примерно по полкило» — 500 г распределяется на оба продукта
func TestPost1417(t *testing.T) {
	input := `И мне тоже пластовой творог и дилижанский сыр, и того и другого примерно по полкило`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «как обычно» без количеств — веса не указаны
func TestPost1415(t *testing.T) {
	input := `Женя, мне как обычно пластовый творог и сыр дилижанский`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", Quantity: 1, MissingWeightG: true},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", Quantity: 1, MissingWeightG: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// 5 маленьких йогуртов = 5 шт по 250; козий сыр без количества — вес не указан
func TestPost1411(t *testing.T) {
	input := `Мне пожалуйста 5 маленьких йогуртов, и дилижанский козий сыр 🌸`
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 250, Quantity: 5},
		{Product: "Дилижанский сыр", Type: "Из козьего молока", Quantity: 1, MissingWeightG: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «маленький» без продукта — непонятно что заказано, позиций нет
func TestPost1406(t *testing.T) {
	input := `Привет 🤗
Можно мне маленький?`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «оба по баночке» без названий продуктов (контекст в предыдущем сообщении) — позиций нет
func TestPost1399(t *testing.T) {
	input := `А можно заказать?
Мне бы оба по баночке, попробовать. 🥹🙏❤️`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// заказ 500 г творога + болтовня с упоминаниями творога — болтовня позиций не добавляет
func TestPost1401(t *testing.T) {
	input := `Женя, а можно пожалуйста еще 500 грамм творога ❤️🙏

Я сделала творожные колечки Жене, а худеющие едят творог вместо десерта с чаем и кофе, и это тоже прекрасно 😁

Поставь пожалуйста нас в очередь на творожок 😁❤️`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «500гр рассыпчатого» без слова «творог» — это тоже творог
func TestPost1389(t *testing.T) {
	input := `Можно мне 500гр творога пластового и 500гр рассыпчатого`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «0.5.кг» с опечаткой = 500 г; «по 300 грамм сыра с травками и без добавок» —
// две позиции сыра по 300 г, вариант в Comment; «козья качотта» — пожелание, не заказ
func TestPost1387(t *testing.T) {
	input := `Женя, привет. Нам пожалуйста:
- 0.5.кг творога рассыпчатого
- по 300 грамм сыра с травками и без добавок

И если будет потом когда-то козья качотта, то тоже хочу 😍`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "с травками"},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "без добавок"},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// нумерованный список: «1.» «2.» — не количества; «плостовой» — опечатка «пластовой»
func TestPost1384(t *testing.T) {
	input := `Привет, можно мне
1. большую ряженку
2. маленький йогурт
3. творог плостовой (500 г)
4. творог из топленого молока (300 г)
?`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 250, Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// нумерованный список; «0.5» = 500 г («0.5.» — с точкой-опечаткой);
// альтернатива в скобках («если не будет топл») — не позиция
func TestPost1383(t *testing.T) {
	input := `Женя, будь добра, мне:
1. 2 большие ряженки 450мл
2. Пластовой творог из топленого молока 0.5 (если не будет топл, то из обычного)
3. Дили сыр 0.5.`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 2},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// вопрос о сроках заказа, продуктов нет — позиций нет
func TestPost1370(t *testing.T) {
	input := `Когда лучше заказать? В конце след недели?`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// вопрос о доставке без продуктов — позиций нет (Ереван упомянут, но заказа нет)
func TestPost1368(t *testing.T) {
	input := `Женя, привет! А когда планируется доставка в Ереван?)`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «сыра по 300 грамм с травками и без» — две позиции сыра с Comment
func TestPost1366(t *testing.T) {
	input := `Женя, привет. Нам как обычно творога 500 грамм и сыра по 300 грамм с травками и без )`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "с травками"},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "без добавок"},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «(грамм 500)» — единица перед числом; два типа творога и большая ряженка
func TestPost1364(t *testing.T) {
	input := `Привет, можно мне
творог пластовой (грамм 500)
творог из топленого молока (300 г)
большую ряженку?`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Пластовой", WeightG: 500, Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// числа без единиц ≥10 — граммы; маленькая ряженка = 250 мл
func TestPost1359(t *testing.T) {
	input := `Женя, привет!
Мне, пожалуйста, дилисыр 300, маленькую ряженку и 250 пластового творога ❤️`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 250, Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 250, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// сыр без количества с явным типом «на коровье молоке» — вес не указан
func TestPost1353(t *testing.T) {
	input := `Привет. Можно мне Дилижанский сыр на коровье молоке?`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", Quantity: 1, MissingWeightG: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «йогурт 0,5» — пол-литра, такого объёма в меню нет: ближайший 450 + Comment
func TestPost1351(t *testing.T) {
	input := `Нужно йогурт 0,5)`
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1, Comment: "нестандартный размер - 0,5"},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// диапазон «грамм 200-300» — верхняя граница + Comment; «столько же» наследует количество
func TestPost1345(t *testing.T) {
	input := `Дилисыр обычный, грамм 200-300.
И столько же Творога пластового из топленого молока, если еще не поздно!`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "просили 200-300"},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1, Comment: "просили 200-300"},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// эмодзи 🙌 не должно мешать; продукт стоит перед весом
func TestParse1509(t *testing.T) {
	input := "Нам творог рассыпчатый 2 кг, пожалуйста 🙌"
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 2000, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «1 большой йогурт» — количество + размер = объём из меню
func TestParse1512(t *testing.T) {
	input := "Привет) можно мне 1 большой йогурт и 1 большую ряженку?"
	expected := []ParsedItem{
		{Product: "Йогурт", Type: "Классический (без наполнителя)", VolumeML: 450, Quantity: 1},
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// вопрос о возможности заказа, продуктов нет — позиций нет
func TestPost1343(t *testing.T) {
	input := `Женя привет! А еще можно сделать заказ? Или я пролетела уже?))`
	expected := []ParsedItem{}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «1 банку топлёного молока» — Молоко «Топленое коровье», объём банки не указан
func TestPost1342(t *testing.T) {
	input := `Женя, привет! 1,5 кг рассыпчатого творога 500 гр дилисыра и 1 банку топлёного молока, пожалуйста!`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1500, Quantity: 1},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 500, Quantity: 1},
		{Product: "Молоко", Type: "Топленое коровье", Quantity: 1, MissingVolumeML: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// перечисление без количеств: ряженка с размером, у творогов вес не указан
func TestPost1340(t *testing.T) {
	input := `Привет, можно мне
большую ряженку,
пластовой творог,
творог из топленого молока?`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Творог", Type: "Пластовой", Quantity: 1, MissingWeightG: true},
		{Product: "Творог", Type: "Пластовой из топленого молока", Quantity: 1, MissingWeightG: true},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «по 300 грамм сыра, с травками и без добавок» — две позиции сыра с Comment
func TestPost1339(t *testing.T) {
	input := `Женя, привет.

Нам пожалуйста по 300 грамм сыра, с травками и без добавок и 500 грамм рассыпчатого творога. ❤️`
	expected := []ParsedItem{
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "с травками"},
		{Product: "Дилижанский сыр", Type: "Из коровьего молока", WeightG: 300, Quantity: 1, Comment: "без добавок"},
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 500, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «козий на пробу 100гр» без слова «сыр» — козий сыр; масло без числа = 1 шт
func TestPost1337(t *testing.T) {
	input := `Женя, привет! 2 большие ряженки(обычные) и все тот же козий на пробу 100гр 🙏
И топленое масло
И пластовой творог 200гр`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 2},
		{Product: "Дилижанский сыр", Type: "Из козьего молока", WeightG: 100, Quantity: 1},
		{Product: "Масло топлёное", Quantity: 1},
		{Product: "Творог", Type: "Пластовой", WeightG: 200, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «5 маленьких с клубникой» — продукт не назван, но наполнитель-клубника
// бывает только у йогурта: 5 маленьких йогуртов с клубникой
func TestPost1334(t *testing.T) {
	input := `Большую ряженку и 5 маленьких с клубникой`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Классическая", VolumeML: 450, Quantity: 1},
		{Product: "Йогурт", Type: "С наполнителем", Filler: "Клубника", VolumeML: 250, Quantity: 5},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «ряженку питьевую» — тип «Питьевая (300 мл)», объём зашит в тип
func TestPost1333(t *testing.T) {
	input := `Ряженку питьевую,
Творог пластовой из топленого молока - 300 г`
	expected := []ParsedItem{
		{Product: "Ряженка", Type: "Питьевая (300 мл)", Quantity: 1},
		{Product: "Творог", Type: "Пластовой из топленого молока", WeightG: 300, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// простой заказ по весу
func TestPost1332(t *testing.T) {
	input := `1 кг рассыпчатого творога`
	expected := []ParsedItem{
		{Product: "Творог", Type: "Рассыпчатый", WeightG: 1000, Quantity: 1},
	}
	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}
