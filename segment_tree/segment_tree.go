package main

import (
	"fmt"
)

type MakeLeafFunc[T any, E any] func(index int, val E) T

// segments range: left segment: [left..mid], right segment: [mid+1..right]
type MergeSegmentsFunc[T any] func(leftSeg, rightSeg T, left, mid, right int) T

type SegmentTree[T any, E any] struct {
	nodes         []T
	makeLeaf      MakeLeafFunc[T, E]
	mergeSegments MergeSegmentsFunc[T]
	size          int
}

func NewSegmentTree[T any, E any](
	data []E,
	makeLeaf MakeLeafFunc[T, E],
	mergeSegments MergeSegmentsFunc[T],
) *SegmentTree[T, E] {

	size := len(data)
	if size == 0 {
		panic("NewSegmentTree: empty data slice is not allowed")
	}

	st := &SegmentTree[T, E]{
		nodes:         make([]T, size*4),
		makeLeaf:      makeLeaf,
		mergeSegments: mergeSegments,
		size:          size}
	st.build(data, 0, 0, size-1)
	return st
}

func (st *SegmentTree[T, E]) build(data []E, pos int, left, right int) {
	if left == right {
		st.nodes[pos] = st.makeLeaf(left, data[left])
		return
	}

	mid := left + (right-left)/2
	leftChild, rightChild := pos*2+1, pos*2+2
	st.build(data, leftChild, left, mid)
	st.build(data, rightChild, mid+1, right)
	st.nodes[pos] = st.mergeSegments(
		st.nodes[leftChild], st.nodes[rightChild],
		left, mid, right)
}

func (st *SegmentTree[T, E]) Query(left, right int) T {
	if !(0 <= left && left < st.size) || !(0 <= right && right < st.size) {
		panic(fmt.Sprintf("SegmentTree.Query: invalid query range: [%v..%v] "+
			"(allowed: [0..%v])", left, right, st.size-1))
	}
	if left > right {
		panic(fmt.Sprintf("SegmentTree.Query: query range must be positive (%v > %v)",
			left, right))
	}

	return st.query(0, 0, st.size-1, left, right)
}

func (st *SegmentTree[T, E]) query(pos int, segLeft, segRight, qLeft, qRight int) T {
	if segLeft == qLeft && segRight == qRight {
		return st.nodes[pos]
	}

	mid := segLeft + (segRight-segLeft)/2
	if qRight <= mid {
		return st.query(pos*2+1, segLeft, mid, qLeft, qRight)
	} else if qLeft > mid {
		return st.query(pos*2+2, mid+1, segRight, qLeft, qRight)
	} else {
		resLeft := st.query(pos*2+1, segLeft, mid, qLeft, mid)
		resRight := st.query(pos*2+2, mid+1, segRight, mid+1, qRight)
		return st.mergeSegments(resLeft, resRight, segLeft, mid, segRight)
	}
}

func (st *SegmentTree[T, E]) Update(index int, value E) {
	if !(0 <= index && index < st.size) {
		panic(fmt.Sprintf("SegmentTree.Update: index (%v) out of range [0..%v]",
			index, st.size-1))
	}

	st.update(0, 0, st.size-1, index, value)
}

func (st *SegmentTree[T, E]) update(pos int, left, right int, index int, value E) {
	if left == right {
		st.nodes[pos] = st.makeLeaf(left, value)
		return
	}

	mid := left + (right-left)/2
	leftChild, rightChild := pos*2+1, pos*2+2
	if index <= mid {
		st.update(leftChild, left, mid, index, value)
	} else {
		st.update(rightChild, mid+1, right, index, value)
	}
	st.nodes[pos] = st.mergeSegments(
		st.nodes[leftChild], st.nodes[rightChild],
		left, mid, right)
}

func (st *SegmentTree[T, E]) Size() int { return st.size }

func (st *SegmentTree[T, E]) Items(key func(node T) E) []E {
	res := make([]E, 0, st.size)

	var dfs func(pos, left, right int)
	dfs = func(pos, left, right int) {
		if left == right {
			res = append(res, key(st.nodes[pos]))
			return
		}

		mid := left + (right-left)/2
		dfs(pos*2+1, left, mid)
		dfs(pos*2+2, mid+1, right)
	}

	dfs(0, 0, st.size-1)
	return res
}

func (st *SegmentTree[T, E]) Items1(key func(node T) E) []E {
	res := make([]E, st.size)
	for i := range res {
		res[i] = key(st.Query(i, i))
	}
	return res
}
