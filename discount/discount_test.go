package discount

import "testing"

func Testプレミアム会員が1000円の商品を購入すると900円になること(t *testing.T) {
	originalPrice := 1000
	status := "Premium"
	expected := 900

	result := calculatePrice(originalPrice, status)
	if result != expected {
		t.Errorf("期待値: %d, 実際の値: %d", expected, result)
	}
}
func Testプレミア会員が999円の商品を購入し通常料金で購入する(t *testing.T) {
	originalPrice := 999
	status := "Premium"
	expected := 999

	result := calculatePrice(originalPrice, status)
	if result != expected {
		t.Errorf("期待値: %d, 実際の値: %d", expected, result)
	}
}
func Test通常会員が1000円の商品を購入した場合割引されないこと(t *testing.T) {
	originalPrice := 1000
	status := "Common"
	expected := 1000

	result := calculatePrice(originalPrice, status)
	if result != expected {
		t.Errorf("期待値: %d, 実際の値: %d", expected, result)
	}
}
func Test割引が少数の場合切り捨てる(t *testing.T) {
	originalPrice := 1111
	status := "Premium"
	expected := 999

	result := calculatePrice(originalPrice, status)
	if result != expected {
		t.Errorf("期待値: %d, 実際の値: %d", expected, result)
	}
}
