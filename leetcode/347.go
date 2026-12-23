package leetcode

import (
	"container/heap"
)

type NumCnt struct {
	num, cnt int
}

type MinHp struct {
	nums []int
	cnts map[int]int
}

func (a MinHp) Len() int           { return len(a.nums) }
func (a MinHp) Swap(i, j int)      { a.nums[i], a.nums[j] = a.nums[j], a.nums[i] }
func (a MinHp) Less(i, j int) bool { return a.cnts[a.nums[i]] < a.cnts[a.nums[j]] }
func (a *MinHp) Push(k any) {
	numCnt := k.(NumCnt)
	a.nums = append(a.nums, numCnt.num)
	a.cnts[numCnt.num] = numCnt.cnt
}
func (a *MinHp) Pop() any {
	old := a.nums
	n := len(old)
	item := old[n-1]
	a.nums = old[:n-1]
	cnt := a.cnts[item]
	delete(a.cnts, item)
	return NumCnt{
		num: item,
		cnt: cnt,
	}
}

func topKFrequent(nums []int, k int) []int {
	numCnts := map[int]int{}
	for _, num := range nums {
		numCnts[num]++
	}
	cntHp := &MinHp{
		cnts: map[int]int{},
	}
	heap.Init(cntHp)
	for num, cnt := range numCnts {
		if cntHp.Len() < k || cntHp.cnts[cntHp.nums[0]] < cnt {
			heap.Push(cntHp, NumCnt{
				num: num,
				cnt: cnt,
			})
		}
		if cntHp.Len() > k {
			heap.Pop(cntHp)
		}
	}
	return cntHp.nums
}
