package main

import (
	"fmt"
	"runtime"
	"sync"
)

var lock1 sync.Mutex
var lock2 sync.Mutex

func main() {

	wg := sync.WaitGroup{}
	wg.Add(2)

	//acquire lock1 in g1
	//try to acquire lock2
	go goroutine1(&wg)

	//acquire lock2 in g2
	//try to acquire lock1

	go goroutine2(&wg)

	wg.Wait()

	fmt.Println("DONE")
}

func goroutine1(wg *sync.WaitGroup) {
	defer wg.Done()

	lock1.Lock()

	runtime.Gosched()
	for !lock2.TryLock() {
		fmt.Println("Lock2 Not Acquired")
	}

	lock1.Unlock()
	lock2.Unlock()

	fmt.Print("G1 done")
}

func goroutine2(wg *sync.WaitGroup) {
	defer wg.Done()

	lock2.Lock()

	runtime.Gosched()
	for !lock1.TryLock() {
		fmt.Println("Lock1 Not Acquired")
	}

	lock1.Unlock()
	lock2.Unlock()

	fmt.Println("G2 done")
}
