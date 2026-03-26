package calculator

import "sort"

type Result struct {
	Packs map[int]int `json:"packs"`
}

func Calculate(order int, sizes []int) Result {
	if order <= 0 || len(sizes) == 0 {
		return Result{Packs: map[int]int{}}
	}

	sorted := make([]int, len(sizes))
	copy(sorted, sizes)
	sort.Sort(sort.Reverse(sort.IntSlice(sorted)))

	maxPack := sorted[0]
	upperBound := order + maxPack

	var bestSum int
	var bestPacks map[int]int
	bestCount := -1

	for target := order; target <= upperBound; target++ {
		packs, ok := decompose(target, sorted)
		if !ok {
			continue
		}

		count := 0
		for _, v := range packs {
			count += v
		}

		if bestCount == -1 || target < bestSum || (target == bestSum && count < bestCount) {
			bestSum = target
			bestPacks = packs
			bestCount = count
		}

		if target == bestSum {
			break
		}
	}

	if bestPacks == nil {
		bestPacks = map[int]int{}
	}

	return Result{Packs: bestPacks}
}

func decompose(target int, sortedSizes []int) (map[int]int, bool) {
	result := make(map[int]int)
	remaining := target

	for _, size := range sortedSizes {
		if size <= 0 {
			continue
		}
		if remaining >= size {
			count := remaining / size
			result[size] = count
			remaining -= count * size
		}
	}

	if remaining != 0 {
		return nil, false
	}

	return result, true
}
