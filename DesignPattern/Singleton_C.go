package main

/*
import (
	"fmt"
	"sync"
)

type config struct {
}

var singleInstance *config
var mu sync.Mutex
var counter int = 1

func createMultiInstance() config {
	if singleInstance == nil {
		mu.Lock()
		defer mu.Unlock()
		if singleInstance == nil {
			fmt.Println("ctreating the inmstance and count is  ", counter)
			singleInstance = &config{}
		} else {
			println("Single instance -1 is already created")
		}
	} else {
		println("Single instance -2 is already created")
	}

	return *singleInstance

}

func main() {
	for i := 0; i < 100; i++ {
		createMultiInstance()
	}
	fmt.Scanln()
}
*/
