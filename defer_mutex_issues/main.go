package main

import (
	"fmt"
	"sync"
)

var lock sync.Mutex
var cache map[string]int = make(map[string]int, 0)

func main() {

	{
		defer lock.Unlock()
		lock.Lock()
		cache["key"] = 1
	}

	{
		defer lock.Unlock()
		lock.Lock()
		value := cache["key"]
		fmt.Printf("value %d", value)
	}

}
