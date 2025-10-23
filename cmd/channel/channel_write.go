package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)

	go func() {
		for i := 1; i <= 5; i++ {
			fmt.Printf("Enviando número %d para canal\n", i)
			ch <- i
			time.Sleep(time.Second)
		}
		close(ch)
	}()

	for num := range ch {
		fmt.Printf("Número recebido %d\n", num)
	}

}
