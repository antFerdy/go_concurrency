package main

import (
	"log"
	"runtime"
)

func endless_loop(name string) {
	for {
		log.Println("Loop: ", name)
	}
}

func main_loop() {
	for i := 0; i < 5; i++ {
		log.Println("Main Loop", i)
		runtime.Gosched()
	}
}

func main() {
	runtime.GOMAXPROCS(1) //creating one processor with one LRQ
	go endless_loop("Goroutine Loop")
	main_loop()
}
