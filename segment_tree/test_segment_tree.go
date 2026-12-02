package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

type STTest struct {
	nums           []int
	stree          *SegmentTree[MinMaxSum, int]
	maxNum, minNum int
}

type MinMaxSum struct {
	min, max int
	sum      int
}

func MakeSTTest(numsSize int, minNum, maxNum int) *STTest {
	nums := GenerateNums(numsSize, minNum, maxNum)
	initNode := func(index int, val int) MinMaxSum {
		return MinMaxSum{min: val, max: val, sum: val}
	}
	buildNode := func(leftChild, rightChild MinMaxSum, left, mid, right int) MinMaxSum {
		return MinMaxSum{
			min: min(leftChild.min, rightChild.min),
			max: max(leftChild.max, rightChild.max),
			sum: leftChild.sum + rightChild.sum}
	}
	return &STTest{
		nums:   nums,
		stree:  NewSegmentTree(nums, initNode, buildNode),
		maxNum: maxNum,
		minNum: minNum}
}

func (t *STTest) TestQuery(left, right int) bool {
	node := t.stree.Query(left, right)
	minNum, maxNum := math.MaxInt, math.MinInt
	sum := 0
	for _, num := range t.nums[left : right+1] {
		minNum = min(minNum, num)
		maxNum = max(maxNum, num)
		sum += num
	}
	return minNum == node.min && maxNum == node.max && sum == node.sum
	// return MinRange(t.nums, left, right) == node.min &&
	// 	MaxRange(t.nums, left, right) == node.max &&
	// 	Sum(t.nums, left, right) == node.sum
}

func (t *STTest) Update(index int, value int) {
	t.nums[index] = value
	t.stree.Update(index, value)
}

// todo: cleanup

func testSegmentTree() {
	const numsLen = 1_000_000
	const minNum = -1_000_000
	const maxNum = 1_000_000
	const loopCount = 1_000

	t := time.Now()
	test := MakeSTTest(numsLen, minNum, maxNum)
	if !slices.Equal(test.nums, test.stree.Items1(func(node MinMaxSum) int { return node.sum })) {
		fmt.Println("nums and ST are not equal")
	}
	for range loopCount {
		left := rand.IntN(numsLen)
		right := left + rand.IntN(numsLen-left)
		if !test.TestQuery(left, right) {
			fmt.Println("test query failed")
		}

		index := rand.IntN(numsLen)
		value := rand.IntN(maxNum-minNum+1) + minNum
		test.Update(index, value)
		if !test.TestQuery(index, index) {
			fmt.Println("test query failed after update")
		}
	}
	fmt.Printf("testSegmentTree() time: %v\n", time.Since(t))
}

func testSegmentTreeItems() {
	const numsLen = 10_000
	const numsLenMaxAdd = 1_000
	const minNum = -1_000_000
	const maxNum = 1_000_000
	const loopCount = 1_000

	makeLeaf := func(index int, val int) int { return val }
	merge := func(leftSeg, rightSeg int, _, _, _ int) int { return leftSeg + rightSeg }
	t := time.Now()
	for range loopCount {
		nums := GenerateNums(numsLen+rand.IntN(numsLenMaxAdd), minNum, maxNum)
		st := NewSegmentTree(nums, makeLeaf, merge)
		items := st.Items(func(node int) int { return node })
		if !slices.Equal(nums, items) {
			fmt.Println("testSegmentTreeItems failed: Items2 are not equal ot ogiginal nums")
		}
	}
	fmt.Printf("testSegmentTreeItems() time: %v\n", time.Since(t))
}

func testSegmentTreePanics() {
	// defer func() { fmt.Println(recover()) }()

	const numsLen = 10
	const minNum = -10
	const maxNum = 10

	makeLeaf := func(index int, val int) int { return val }
	merge := func(leftSeg, rightSeg int, _, _, _ int) int { return leftSeg + rightSeg }

	nums := GenerateNums(numsLen, minNum, maxNum)
	// nums := GenerateNums(0, minNum, maxNum)
	st := NewSegmentTree(nums, makeLeaf, merge)

	st.Query(-1, numsLen-1)
	st.Query(0, numsLen)
	st.Query(-1, numsLen)
	st.Query(0, numsLen-1)

	st.Query(1, 1)
	st.Query(2, 1)

	st.Update(-1, 0)
	st.Update(numsLen, 0)
	st.Update(0, 0)
	st.Update(numsLen-1, 0)
}
