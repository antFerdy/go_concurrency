package main

import (
	"log"
	"sync"
	"time"
)

func main() {
	// launchingAndWaiting()
	// negativeWaitGroup()

	waitingWithoutCounter()
	time.Sleep(time.Second)
}

func launchingAndWaiting() {

	var wg sync.WaitGroup
	wg.Add(5)
	for i := 0; i < 5; i++ {
		go func() {
			defer wg.Done()
			log.Println("Launched goroutine: ", i)
		}()
	}

	log.Println("Waiting execution")
	wg.Wait()
}

func negativeWaitGroup() {
	var wg sync.WaitGroup
	wg.Add(-100)
}

func waitingWithoutCounter() {
	wg := sync.WaitGroup{}
	log.Println("Wait is started")
	wg.Wait()
	log.Println("Wait is over")
}
