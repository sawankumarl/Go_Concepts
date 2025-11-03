package main

/*import "fmt"

func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, values := range nums {
			out <- values
		}
		close(out)
	}()
	return out
}

func sqaure(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for finalV := range in {
			out <- finalV * finalV
		}
		close(out)
	}()
	return out
}

func main() {
	in := generator(2, 3)
	out := sqaure(in)
	for i := range out {
		fmt.Println(i)
	}
}
*/
