package calculator

import (
	"testing"
)

func TestCalculate(t *testing.T) {
	defaultSizes := []int{250, 500, 1000, 2000, 5000}

	tests := []struct {
		name     string
		order    int
		sizes    []int
		expected map[int]int
	}{
		{
			name:     "order 1 item",
			order:    1,
			sizes:    defaultSizes,
			expected: map[int]int{250: 1},
		},
		{
			name:     "order exactly 250",
			order:    250,
			sizes:    defaultSizes,
			expected: map[int]int{250: 1},
		},
		{
			name:     "order 251 items",
			order:    251,
			sizes:    defaultSizes,
			expected: map[int]int{500: 1},
		},
		{
			name:     "order 501 items",
			order:    501,
			sizes:    defaultSizes,
			expected: map[int]int{500: 1, 250: 1},
		},
		{
			name:     "order 12001 items",
			order:    12001,
			sizes:    defaultSizes,
			expected: map[int]int{5000: 2, 2000: 1, 250: 1},
		},
		{
			name:     "order exactly 5000",
			order:    5000,
			sizes:    defaultSizes,
			expected: map[int]int{5000: 1},
		},
		{
			name:     "order exactly 10000",
			order:    10000,
			sizes:    defaultSizes,
			expected: map[int]int{5000: 2},
		},
		{
			name:     "order 500",
			order:    500,
			sizes:    defaultSizes,
			expected: map[int]int{500: 1},
		},
		{
			name:     "order 750",
			order:    750,
			sizes:    defaultSizes,
			expected: map[int]int{500: 1, 250: 1},
		},
		{
			name:     "order 0 items",
			order:    0,
			sizes:    defaultSizes,
			expected: map[int]int{},
		},
		{
			name:     "negative order",
			order:    -5,
			sizes:    defaultSizes,
			expected: map[int]int{},
		},
		{
			name:     "empty sizes",
			order:    100,
			sizes:    []int{},
			expected: map[int]int{},
		},
		{
			name:     "hint case: sizes 5 and 12, order 14",
			order:    14,
			sizes:    []int{5, 12},
			expected: map[int]int{5: 3},
		},
		{
			name:     "custom sizes exact match",
			order:    263,
			sizes:    []int{23, 31, 53},
			expected: map[int]int{31: 7, 23: 2},
		},
		{
			name:     "single pack size",
			order:    1,
			sizes:    []int{100},
			expected: map[int]int{100: 1},
		},
		{
			name:     "single pack size exact",
			order:    300,
			sizes:    []int{100},
			expected: map[int]int{100: 3},
		},
		{
			name:     "large order",
			order:    25001,
			sizes:    defaultSizes,
			expected: map[int]int{5000: 5, 250: 1},
		},
		{
			name:     "non-greedy decomposition needed",
			order:    9,
			sizes:    []int{3, 5},
			expected: map[int]int{3: 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Calculate(tt.order, tt.sizes)

			if len(result.Packs) != len(tt.expected) {
				t.Errorf("expected %d pack types, got %d: %v", len(tt.expected), len(result.Packs), result.Packs)
				return
			}

			for size, qty := range tt.expected {
				if result.Packs[size] != qty {
					t.Errorf("expected %dx%d, got %dx%d in result %v", qty, size, result.Packs[size], size, result.Packs)
				}
			}

			total := 0
			for size, qty := range result.Packs {
				total += size * qty
			}
			if tt.order > 0 && len(tt.sizes) > 0 && total < tt.order {
				t.Errorf("total items %d is less than order %d", total, tt.order)
			}
		})
	}
}

func TestCalculateMinimizesItems(t *testing.T) {
	sizes := []int{250, 500, 1000, 2000, 5000}

	result := Calculate(251, sizes)
	total := 0
	for size, qty := range result.Packs {
		total += size * qty
	}

	if total != 500 {
		t.Errorf("expected total 500 for order 251, got %d", total)
	}
}

func TestCalculateMinimizesPacks(t *testing.T) {
	sizes := []int{250, 500}

	result := Calculate(500, sizes)

	if result.Packs[500] != 1 {
		t.Errorf("expected 1x500, got %v", result.Packs)
	}

	if _, has250 := result.Packs[250]; has250 {
		t.Errorf("should use 1x500 not 2x250: %v", result.Packs)
	}
}

func TestHintCase(t *testing.T) {
	result := Calculate(14, []int{5, 12})

	if result.Packs[5] != 3 {
		t.Errorf("expected 3x5 for order 14 with sizes [5,12], got %v", result.Packs)
	}

	total := 0
	for size, qty := range result.Packs {
		total += size * qty
	}
	if total != 15 {
		t.Errorf("expected total 15, got %d", total)
	}
}
