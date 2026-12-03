package main

import "container/list"

type KeyVal[K comparable, V any] struct {
	Key K
	Val V
}

func NewKeyVal[K comparable, V any](key K, val V) KeyVal[K, V] {
	return KeyVal[K, V]{
		Key: key,
		Val: val}
}

type OrdMap[K comparable, V any] struct {
	items *list.List
	links map[K]*list.Element
}

func NewOrdMap[K comparable, V any]() *OrdMap[K, V] {
	return &OrdMap[K, V]{
		items: list.New(),
		links: map[K]*list.Element{}}
}

func (om *OrdMap[K, V]) Size() int { return om.items.Len() }

// Put puts key, val to the back of the map and returns true if key wasn't in
// the map, and it updates value of the key to val and returns false if the key
// is aldeary in the map
func (om *OrdMap[K, V]) Put(key K, val V) bool { return om.PutBack(key, val) }

func (om *OrdMap[K, V]) Get(key K) (V, bool) {
	link, exists := om.links[key]
	if !exists {
		var dummy V
		return dummy, false
	}
	return link.Value.(KeyVal[K, V]).Val, true
}

func (om *OrdMap[K, V]) Remove(key K) bool {
	link, exists := om.links[key]
	if !exists {
		return false
	}
	om.items.Remove(link)
	om.links[key] = nil
	delete(om.links, key)
	return true
}

func (om *OrdMap[K, V]) Exists(key K) bool {
	_, exists := om.links[key]
	return exists
}

// PutBack puts key, val to the back of the map if the map does not contain
// key yet. Otherwise it updates the value of key
func (om *OrdMap[K, V]) PutBack(key K, val V) bool {
	link, exists := om.links[key]
	if exists {
		link.Value = KeyVal[K, V]{Key: key, Val: val}
	} else {
		om.links[key] = om.items.PushBack(KeyVal[K, V]{Key: key, Val: val})
	}
	return !exists
}

func (om *OrdMap[K, V]) PutFront(key K, val V) bool {
	link, exists := om.links[key]
	if exists {
		link.Value = KeyVal[K, V]{Key: key, Val: val}
	} else {
		om.links[key] = om.items.PushFront(KeyVal[K, V]{Key: key, Val: val})
	}
	return !exists
}

func (om *OrdMap[K, V]) Back() (key K, val V, exists bool) {
	if om.Size() == 0 {
		return key, val, false
	}
	kv := om.items.Back().Value.(KeyVal[K, V])
	return kv.Key, kv.Val, true
}

func (om *OrdMap[K, V]) Front() (key K, val V, exists bool) {
	if om.Size() == 0 {
		return key, val, false
	}
	kv := om.items.Front().Value.(KeyVal[K, V])
	return kv.Key, kv.Val, true
}

func (om *OrdMap[K, V]) InsertAfter(markKey, key K, val V) bool {
	mark, ok := om.links[markKey]
	if !ok {
		return false
	}
	if item, ok := om.links[key]; !ok {
		om.links[key] = om.items.InsertAfter(KeyVal[K, V]{key, val}, mark)
	} else {
		om.items.MoveAfter(item, mark)
		item.Value = KeyVal[K, V]{Key: key, Val: val}
	}
	return true
}

func (om *OrdMap[K, V]) InsertBefore(markKey, key K, val V) bool {
	mark, ok := om.links[markKey]
	if !ok {
		return false
	}
	if item, ok := om.links[key]; !ok {
		om.links[key] = om.items.InsertBefore(KeyVal[K, V]{key, val}, mark)
	} else {
		om.items.MoveBefore(item, mark)
		item.Value = KeyVal[K, V]{Key: key, Val: val}
	}
	return true
}

func (om *OrdMap[K, V]) GetIter() *Iter[K, V] { return om.GetIterFront() }

func (om *OrdMap[K, V]) GetIterFront() *Iter[K, V] {
	return &Iter[K, V]{item: om.items.Front()}
}

func (om *OrdMap[K, V]) GetIterBack() *Iter[K, V] {
	return &Iter[K, V]{item: om.items.Back()}
}

func (om *OrdMap[K, V]) GetIterAt(key K) *Iter[K, V] {
	link, ok := om.links[key]
	if !ok {
		return &Iter[K, V]{item: nil}
	}
	return &Iter[K, V]{item: link}
}

// func (om *OrdMap[K, V]) () {}

// Iterator

type Iter[K comparable, V any] struct {
	item *list.Element
}

func (i *Iter[K, V]) Key() K { return i.item.Value.(KeyVal[K, V]).Key }

func (i *Iter[K, V]) Val() V { return i.item.Value.(KeyVal[K, V]).Val }

func (i *Iter[K, V]) KeyVal() (K, V) {
	kv := i.item.Value.(KeyVal[K, V])
	return kv.Key, kv.Val
}

func (i *Iter[K, V]) End() bool { return i.item == nil }

func (i *Iter[K, V]) GoNext() bool {
	if i.item == nil {
		return false
	}
	i.item = i.item.Next()
	return true
}

func (i *Iter[K, V]) GoPrev() bool {
	if i.item == nil {
		return false
	}
	i.item = i.item.Prev()
	return true
}

func (i *Iter[K, V]) HasNext() bool {
	return i.item != nil && i.item.Next() != nil
}

func (i *Iter[K, V]) HasPrev() bool {
	return i.item != nil && i.item.Prev() != nil
}

// func (i *Iter[K, V]) () {}

// Size()
// Put(key, val) // same as PushBack()
// Get(key) (val, bool)
// Remove(key)
// Exists(key)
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
// Key()
// Val()
// KeyVal()
// Get() (key, val) ?
// GoNext()
// GoPrev()
// HasNext() bool ?
// hasPrev() bool ?
// End()
