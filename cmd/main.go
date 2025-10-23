package main

import (
	"buscador/internal/fetcher"
	"fmt"
	"sync"
	"time"
)

func main() {
	start := time.Now()
	priceChannel := make(chan float64)
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		var totalPrice float64
		countPrice := 0.0
		for price := range priceChannel {
			totalPrice += price
			countPrice++
			fmt.Printf("R$ %.2f \n", price)
			fmt.Printf("Preço médio: R$ %.2f\n", totalPrice/countPrice)
		}
	}()

	go func() {
		defer wg.Done()
		priceChannel <- fetcher.FetcherPriceFromSite1()
	}()
	go func() {
		defer wg.Done()
		priceChannel <- fetcher.FetcherPriceFromSite2()
	}()
	go func() {
		defer wg.Done()
		priceChannel <- fetcher.FetcherPriceFromSite3()
	}()
	wg.Wait()
	close(priceChannel)

	fmt.Printf("Tempo: %s\n", time.Since(start))
}
