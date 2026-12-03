package main

import "container/list"

type KeyValue[K comparable, V any] struct {
	Key K
	Val V
}

type OrdMap[K comparable, V any] struct {
	list  *list.List
	items map[K]*list.Element
}

// Size()
// Put(key, val) // same as PushBack()
// Get(key) val
// Exist(key)
// Remove(key)
// PutBack(key, val)
// PutFront(key, val)
// PutAfter(key, key, val)
// PutBefore(key, key, val)
// Front() (key, val)
// Back() (key, val)
// GetIter() // same as GetIterFront()
// GetIterBack()
// GetIterFront()
// GetIterAt(key)

// iterator (old, modern)
// Val()
// Key()
// KeyVal()
// Get() (key, val) ?
// GoNext()
// GoPrev()
// End()
