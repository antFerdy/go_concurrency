package main

import (
	"fmt"
	"sync"
	"time"
)

var mu sync.Mutex

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		sectionA()
	}()

	time.Sleep(100 * time.Millisecond)

	go func() {
		defer wg.Done()
		sectionB()
	}()

	wg.Wait()
}

func sectionA() {
	mu.Lock()
	defer mu.Unlock()

	fmt.Println("A: entered critical section")
	time.Sleep(2 * time.Second)
	fmt.Println("A: leaving critical section")
}

func sectionB() {
	fmt.Println("B: attempting to acquire lock")

	mu.Lock()
	defer mu.Unlock()

	fmt.Println("B: entered critical section")
}
