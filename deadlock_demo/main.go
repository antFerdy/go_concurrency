package main

import (
	"log"
	"sync"
)

func main() {
	// dataRace()

	mutexDemo()
}

func dataRace() {
	counter := 0

	var wg sync.WaitGroup
	wg.Add(1000)
	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()

			counter++
		}()
	}

	wg.Wait()
	log.Println("Counter value", counter)
}

func mutexDemo() {
	counter := 0
	lock := sync.Mutex{}

	var wg sync.WaitGroup
	wg.Add(1000)
	for i := 0; i < 1000; i++ {
		go func() {
			defer wg.Done()

			lock.Lock()
			counter++
			lock.Unlock()
		}()
	}

	wg.Wait()
	log.Println("Counter value", counter)
}
