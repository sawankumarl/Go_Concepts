package main

/*
import (
	"fmt"
	"sync"
)

func main() {
	in := generator(4, 9)

	ch1 := square(in)
	ch2 := square(in)
	finalChannel := merge(ch1, ch2)

	for finalChannelValues := range finalChannel {
		fmt.Println(finalChannelValues)
	}
}

func merge(cs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	outfunc := func(c <-chan int) {
		defer wg.Done()
		for n := range c {
			out <- n
		}
	}

	wg.Add(len(cs))
	for _, c := range cs {
		go outfunc(c)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, value := range nums {
			out <- value
		}
		close(out)
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for finalV := range in {
			out <- finalV * finalV
		}
		close(out)
	}()
	return out
}
*/
