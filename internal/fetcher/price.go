package fetcher

import (
	"math/rand/v2"
	"time"
)

// Buscar Preços em Diferentes Sites
// Simular um site que demora 1 segundo

func FetcherPriceFromSite1() float64 {
	time.Sleep(1 * time.Second)
	return rand.Float64() * 100
}

func FetcherPriceFromSite2() float64 {
	time.Sleep(3 * time.Second)
	return rand.Float64() * 100
}

func FetcherPriceFromSite3() float64 {
	time.Sleep(2 * time.Second)
	return rand.Float64() * 100
}
