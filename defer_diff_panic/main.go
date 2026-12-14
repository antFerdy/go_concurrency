package main

import (
	"log"
	"time"
)

func main() {
	defer func() {
		v := recover()
		if v != nil {
			log.Println("recovering")
		}
	}()

	go func() {
		// defer func() {
		// 	v := recover()
		// 	if v != nil {
		// 		log.Printf("Fuckkk %s", v)
		// 	}
		// }()

		log.Println("Lauching new routine")
		panic("aaaaahhh!")
	}()

	time.Sleep(2 * time.Second)
}
