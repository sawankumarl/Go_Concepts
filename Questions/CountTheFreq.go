package main

import (
	"fmt"
)

func CounttheFreq(list []string) {
	myhashmap := make(map[string]int)

	for i := 0; i < len(list); i++ {
		val := list[i]
		myhashmap[val]++
	}
	for key, value := range myhashmap {
		fmt.Printf("%s occurs %d times\n", key, value)
	}

}
func main() {

	list := []string{"A", "B", "C", "A", "A"}
	CounttheFreq(list)

}
