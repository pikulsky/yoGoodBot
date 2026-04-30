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
