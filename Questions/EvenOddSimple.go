package main

/*
import (
	"fmt"
)

func printEven(oddch, evench chan int, done chan bool, max int) {
	for {
		num, ok := <-evench
		if !ok {
			done <- true
			return
		}
		if num > max {
			close(oddch)
			done <- true
			return

		}
		fmt.Println("Even num ", num)
		oddch <- num + 1
	}
}

func printOdd(oddch, evench chan int, done chan bool, max int) {
	for {
		num, ok := <-oddch
		{
			if !ok {
				done <- true
				return

			}
			if num > max {
				close(evench)
				done <- true
				return
			}
			fmt.Println("Odd num", num)
			evench <- num + 1
		}
	}

}
func main() {

	max := 10
	evench := make(chan int)
	oddch := make(chan int)
	done := make(chan bool, 2)

	go printEven(oddch, evench, done, max)
	go printOdd(oddch, evench, done, max)

	oddch <- 1

	<-done
	<-done

}
*/
