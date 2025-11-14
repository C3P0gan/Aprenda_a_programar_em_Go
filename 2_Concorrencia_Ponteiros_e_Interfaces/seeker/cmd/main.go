package main

import (
	"fmt"
	"seeker/internal/fetcher"
	"seeker/internal/models"
	"seeker/internal/processor"
	"time"
)

func main() {
	start := time.Now()
	// buffer
	priceChannel := make(chan models.PriceDetail, 4)
	// len(valores no buffer) e cap(tamanho máximo)
	done := make(chan bool)

	go fetcher.FetchPrices(priceChannel)
	go processor.ShowPriceAVG(priceChannel, done)

	<-done
	fmt.Printf("\nTime elapsed: %s\n", time.Since(start))
}
