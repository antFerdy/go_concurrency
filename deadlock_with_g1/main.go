package main

import (
	"fmt"
	"sync"
	"time"
)

// Deadlock on 2 diff locks
func main() {

	var lock1 sync.Mutex
	var lock2 sync.Mutex

	wg := sync.WaitGroup{}

	wg.Add(1000)
	for i := 0; i < 500; i++ {
		go func() {
			defer wg.Done()
			lockAndChange(&lock1, &lock2)
		}()
	}

	for i := 0; i < 500; i++ {
		go func() {
			defer wg.Done()
			lockAndChange(&lock2, &lock1)
		}()
	}

	time.Sleep(10 * time.Millisecond)

	go func() {
		fmt.Println("Tick")
		time.Sleep(1 * time.Second)
	}()

	wg.Wait()
}

func lockAndChange(lock1, lock2 *sync.Mutex) {
	lock1.Lock()
	lock2.Lock()

	fmt.Println("Locked")

	lock1.Unlock()
	lock2.Unlock()
}
