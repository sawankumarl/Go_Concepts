package main

/*import (
	"fmt"
	"sync"
)

func DummyFunc(in chan string, out chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range in {
		out <- msg
	}

	close(out)
}

func main() {
	fmt.Println("Start with main")
	in := make(chan string)
	out := make(chan string)

	var wg sync.WaitGroup

	wg.Add(1)

	go DummyFunc(in, out, &wg)
	go func() {
		for i := 0; i < 5; i++ {
			in <- fmt.Sprintf("Message %d", i)
		}
		close(in)
	}()

	go func() {
		for msg := range out {
			fmt.Println("Received in main:", msg)
		}
	}()
	wg.Wait()
	fmt.Println("End with main")
}
*/
