package main

import (
	"log"
	"sync"
)

func main() {

	wg := sync.WaitGroup{}

	wg.Add(1)
	done(wg)

	log.Println("Started waiting")
	wg.Wait()

	log.Println("Done waiting")
}

func done(wg sync.WaitGroup) {
	wg.Done()
}
