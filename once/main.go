package main

import (
	"fmt"
	"sync"
)

func main() {

	wg := sync.WaitGroup{}
	onceLock := sync.Once{}

	wg.Add(500)
	for i := 0; i < 500; i++ {
		go func() {
			defer wg.Done()
			initData(&onceLock)
		}()
	}

	wg.Done()
}

func initData(once *sync.Once) {

	once.Do(func() {
		fmt.Println("I should work only once!")
	})
}
