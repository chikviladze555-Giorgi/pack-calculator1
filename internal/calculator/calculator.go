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

	dp := make([]int, upperBound+1)
	from := make([]int, upperBound+1)
	for i := 1; i <= upperBound; i++ {
		dp[i] = -1
	}

	for i := 1; i <= upperBound; i++ {
		for _, size := range sorted {
			if size <= i && dp[i-size] >= 0 {
				if dp[i] == -1 || dp[i-size]+1 < dp[i] {
					dp[i] = dp[i-size] + 1
					from[i] = size
				}
			}
		}
	}

	for target := order; target <= upperBound; target++ {
		if dp[target] >= 0 {
			result := make(map[int]int)
			rem := target
			for rem > 0 {
				result[from[rem]]++
				rem -= from[rem]
			}
			return Result{Packs: result}
		}
	}

	return Result{Packs: map[int]int{}}
}
