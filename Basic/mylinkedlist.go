package main

/*
import (
	"fmt"
)

type Node struct {
	data int
	next *Node
}

type linkedlist struct {
	head *Node
}

func (l *linkedlist) InsertAtEnd(val int) {

	newNode := &Node{data: val}

	if l.head == nil {
		l.head = newNode
		return
	}

	current := l.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode

}
func (l *linkedlist) InsertAtBeginning(val int) {
	newNode := &Node{data: val}
	newNode.next = l.head
	l.head = newNode

}

func (l *linkedlist) Display() {
	current := l.head
	for current != nil {
		fmt.Printf("%d -> ", current.data)
		current = current.next
	}
	fmt.Println("nil")

}

func (l *linkedlist) DeleteByValue(val int) {

	if l.head == nil {
		fmt.Println("Nothing to delete")
	}

	if l.head.data == val {
		l.head = l.head.next
		return
	}

	previous := l.head
	current := l.head.next

	for current != nil {
		if current.data == val {
			previous.next = current.next
			return
		}
		previous = current
		current = current.next
	}
	fmt.Println("nil")
}

func main() {
	fmt.Println("Hello linkedin list")

	list := linkedlist{}

	list.InsertAtEnd(10)
	list.InsertAtEnd(20)
	list.InsertAtEnd(30)
	list.InsertAtBeginning(5)
	list.InsertAtBeginning(1)

	fmt.Println("Linked List:")
	list.Display()

	list.DeleteByValue(20)
	fmt.Println("\nAfter deleting 20:")
	list.Display()
}
*/
