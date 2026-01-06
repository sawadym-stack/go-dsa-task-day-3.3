package main

import "fmt"

type Node struct{
	data int
	next *Node
	prev *Node
}

type DoublyLinkedList struct{
	head *Node
	tail *Node
}

func (dll *DoublyLinkedList) InsertFront(val int){
	newNode:=&Node{data: val}

	if dll.head ==nil{
       dll.head=newNode
	   dll.tail=newNode
	   return
	}

	newNode.next=dll.head
	dll.head.prev=newNode
	dll.head=newNode
}

func (dll *DoublyLinkedList) DeleteLast(){
	if dll.tail==nil{
		fmt.Println("list is empty")
	}

	if dll.head ==dll.tail{
		dll.head=nil
		dll.tail=nil
		return
	}
	dll.tail=dll.tail.prev
	dll.tail.next=nil
}

func (dll *DoublyLinkedList) Print(){
	current:=dll.head
	for current!=nil{
		fmt.Print(current.data,"<->")
		current=current.next
	}
	fmt.Println("nil")
}

func main(){
   dll:=DoublyLinkedList{}
   dll.InsertFront(10)
   dll.InsertFront(20)
   dll.Print()

   dll.DeleteLast()
   dll.Print()
   
}