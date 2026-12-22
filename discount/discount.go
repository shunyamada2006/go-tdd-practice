package discount

func calculatePrice(originalPrice int, status string) int {
	finalPrice := originalPrice
	if status == "Premium" && originalPrice >= 1000 {
		finalPrice = (originalPrice * 9) / 10
	}
	return finalPrice
}
