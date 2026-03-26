package store

import (
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	s := New([]int{250, 500, 1000})
	sizes := s.GetSizes()

	if len(sizes) != 3 {
		t.Fatalf("expected 3 sizes, got %d", len(sizes))
	}

	expected := []int{250, 500, 1000}
	for i, v := range expected {
		if sizes[i] != v {
			t.Errorf("expected sizes[%d]=%d, got %d", i, v, sizes[i])
		}
	}
}

func TestSetSizes(t *testing.T) {
	s := New([]int{250})
	s.SetSizes([]int{100, 200, 300})
	sizes := s.GetSizes()

	if len(sizes) != 3 {
		t.Fatalf("expected 3 sizes, got %d", len(sizes))
	}

	if sizes[0] != 100 || sizes[1] != 200 || sizes[2] != 300 {
		t.Errorf("unexpected sizes: %v", sizes)
	}
}

func TestGetSizesReturnsCopy(t *testing.T) {
	s := New([]int{250, 500})
	sizes := s.GetSizes()
	sizes[0] = 999

	original := s.GetSizes()
	if original[0] != 250 {
		t.Error("GetSizes should return a copy, not a reference")
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := New([]int{250, 500, 1000})
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			s.SetSizes([]int{100, 200})
		}()
		go func() {
			defer wg.Done()
			s.GetSizes()
		}()
	}

	wg.Wait()
}
