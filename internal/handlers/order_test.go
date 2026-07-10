package handlers

import (
	"reflect"
	"testing"
)

func TestParseOrderItemsAggregationAndNormalization(t *testing.T) {
	input := "Женя привет! 1,5 кг рассыпчатого творога и 500 г дилисыр"
	expected := []ParsedItem{
		{Amount: 1500, Unit: "грамм", Product: "рассыпчатого творога"},
		{Amount: 500, Unit: "грамм", Product: "сыр дилижанский"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// большой / маленький → объём из меню; пластовый творог как отдельный тип
func TestParse1518(t *testing.T) {
    t.Skip("1518")

	input := "Привет) \n1 йогурт большой\n1 ряженка большая \n1 творог пластовый 500 грамм"
	expected := []ParsedItem{
		{Amount: 450, Unit: "грамм", Product: "йогурт"},
		{Amount: 450, Unit: "грамм", Product: "ряженка"},
		{Amount: 500, Unit: "грамм", Product: "творог пластовый"},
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
		{Amount: 450, Unit: "грамм", Product: "сыр дилижанский"},
		{Amount: 450, Unit: "грамм", Product: "творог"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// продукт перед количеством («Творог рассыпчатый 1 кг»)
func TestParse1175(t *testing.T) {
    t.Skip("1175")

	input := "Творог рассыпчатый 1 кг\nРяженка 250 мл"
	expected := []ParsedItem{
		{Amount: 1000, Unit: "грамм", Product: "рассыпчатого творога"},
		{Amount: 250, Unit: "грамм", Product: "ряженка"},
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
		{Amount: 1000, Unit: "грамм", Product: "рассыпчатого творога"},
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
		{Amount: 1500, Unit: "грамм", Product: "рассыпчатого творога"},
		{Amount: 500, Unit: "грамм", Product: "сыр дилижанский"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// без явного числа, только модификатор «большой/большую»
func TestParse1360(t *testing.T) {
    t.Skip("1360")

	input := "Нам пожалуйста йогурт большой и ряженку тоже большую"
	expected := []ParsedItem{
		{Amount: 450, Unit: "грамм", Product: "йогурт"},
		{Amount: 450, Unit: "грамм", Product: "ряженка"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// количество × фиксированный объём из меню («2 ряженки маленькие» = 2×250)
func TestParse1372(t *testing.T) {
    t.Skip("1372")

	input := "привет! хочу заказать 2 ряженки маленькие и 500 гр рассыпчатого творога, если возможнл"
	expected := []ParsedItem{
		{Amount: 500, Unit: "грамм", Product: "ряженка"},
		{Amount: 500, Unit: "грамм", Product: "рассыпчатого творога"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// два продукта + упоминание масла без граммов (масло игнорируется)
func TestParse1414(t *testing.T) {
	input := "Женя, привет! 1 кг рассыпчатого творога 500 гр дилисыра и баночку топлёного масла, пожалуйста!"
	expected := []ParsedItem{
		{Amount: 1000, Unit: "грамм", Product: "рассыпчатого творога"},
		{Amount: 500, Unit: "грамм", Product: "сыр дилижанский"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// эмодзи 🙏🏼 не должно попасть в название продукта
func TestParse1486(t *testing.T) {
    t.Skip("1486")

	input := "Женя можно творог 300 грамм 🙏🏼"
	expected := []ParsedItem{
		{Amount: 300, Unit: "грамм", Product: "творог"},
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
		{Amount: 2000, Unit: "грамм", Product: "рассыпчатого творога"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}

// «1 большой» → объём 450 мл из меню
func TestParse1512(t *testing.T) {
    t.Skip("1512")

	input := "Привет) можно мне 1 большой йогурт и 1 большую ряженку?"
	expected := []ParsedItem{
		{Amount: 450, Unit: "грамм", Product: "йогурт"},
		{Amount: 450, Unit: "грамм", Product: "ряженка"},
	}

	result := parseOrderItems(input)
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("expected %+v, got %+v", expected, result)
	}
}
