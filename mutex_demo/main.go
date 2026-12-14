package main

import (
	"fmt"
	"sync"
)

func main() {

	lock := sync.Mutex{}

	lock.Lock()

	go func() {
		defer lock.Unlock()
		fmt.Println("Hi first!")
	}()

	lock.Lock() //Main G is waiting
	fmt.Println("Bye!")
}
