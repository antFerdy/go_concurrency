package main

import (
	"fmt"
	"sync"
)

var counter int
var globalLock sync.Mutex

func main() {
	demo4()
}

func demo1() {
	var text string

	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		text = "hello world!"
	}()

	go func() {
		defer wg.Done()
		fmt.Println(text)
	}()

	wg.Wait()
}

func demo2() {

	var text string

	lock := sync.Mutex{}

	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		lock.Lock()
		text = "hello world!"
		lock.Unlock()
	}()

	go func() {
		defer wg.Done()
		lock.Lock()
		fmt.Println(text)
		lock.Unlock()
	}()

	wg.Wait()

}

func demo3() {

	var text string

	lock := sync.Mutex{}

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		lock.Lock()
		text = "hello world!"
		lock.Unlock()
	}()

	wg.Wait()

	wg.Add(1)
	go func() {
		defer wg.Done()
		lock.Lock()
		fmt.Println(text)
		lock.Unlock()
	}()

	wg.Wait()

}

func demo4() {

	localWg := sync.WaitGroup{}
	localWg.Add(2)

	go func() {
		defer localWg.Done()

		for i := 0; i < 5000; i++ {
			inc()
		}
	}()

	go func() {
		defer localWg.Done()
		for i := 0; i < 5000; i++ {
			inc()
		}
	}()

	localWg.Wait()
	fmt.Println(counter)
}

func inc() {
	globalLock.Lock()
	counter++
	globalLock.Unlock()
}

func withLock(mutex *sync.Mutex, action func()) {
	if action == nil {
		return
	}

	defer mutex.Unlock()
	mutex.Lock()
	action()
}
