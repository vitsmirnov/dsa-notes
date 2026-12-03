package main

import "fmt"

func main() {
	ordMapDemo()
}

func ordMapDemo() {
	om := NewOrdMap[int, int]()
	om.Put(2, 2)
	om.Put(4, 4)
	om.PutFront(1, 1)
	om.InsertAfter(2, 3, 3)
	om.Put(5, 5)
	om.Remove(5)
	om.Put(5, 5)
	v, _ := om.Get(3)
	om.InsertBefore(5, 3, v)
	for it := om.GetIter(); !it.End(); it.GoNext() {
		fmt.Println(it.KeyVal())
	}
}
