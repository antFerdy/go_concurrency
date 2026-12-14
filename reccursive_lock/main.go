package main

import (
	"fmt"
	"sync"
)

type Locable[T any] struct {
	sync.Mutex
	internalData T
}

func (l *Locable[T]) Set(data T) {
	l.Lock()

	// l.Get() //Reccursive lock
	l.internal() // Correct solution

	l.internalData = data
	l.Unlock()
}

func (l *Locable[T]) Get() T {
	defer l.Unlock()
	l.Lock()

	return l.internalData
}

func (l *Locable[T]) internal() T {
	return l.internalData
}

func main() {
	locableString := Locable[string]{}
	locableString.Set("Check")

	fmt.Println(locableString.Get())
}
