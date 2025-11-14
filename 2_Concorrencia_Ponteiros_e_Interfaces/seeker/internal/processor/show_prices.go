package processor

import (
	"fmt"
	"seeker/internal/models"
)

func ShowPriceAVG(priceChannel <-chan models.PriceDetail, done chan<- bool) {
	var totalPrice float64
	countPrices := 0.0

	for price := range priceChannel {
		totalPrice += price.Value
		countPrices++
		avgPrice := totalPrice / countPrices
		fmt.Printf("[%s] Price received from %s | R$%.2f | Average price: R$%.2f\n",
			price.Timestamp.Format("2006-Jan-02 15:04:05"), price.StoreName, price.Value, avgPrice)
	}

	done <- true
}
