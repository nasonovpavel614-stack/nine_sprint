package main

import (
	"math"
	"reflect"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size zero returns nil", func(t *testing.T) {
		result := generateRandomElements(0)
		if result != nil {
			t.Errorf("ожидался nil при size=0, получен слайс длиной %d", len(result))
		}
	})

	t.Run("negative size returns nil", func(t *testing.T) {
		result := generateRandomElements(-5)
		if result != nil {
			t.Errorf("ожидался nil при отрицательном size, получен слайс длиной %d", len(result))
		}
	})

	t.Run("positive size returns slice of correct length", func(t *testing.T) {
		size := 100
		result := generateRandomElements(size)
		if result == nil {
			t.Fatal("ожидался непустой слайс")
		}
		if len(result) != size {
			t.Errorf("ожидалась длина %d, получена %d", size, len(result))
		}
	})

	t.Run("all elements are positive", func(t *testing.T) {
		result := generateRandomElements(1000)
		if result == nil {
			t.Fatal("ожидался непустой слайс")
		}
		for i, v := range result {
			if v <= 0 {
				t.Errorf("элемент [%d] = %d, ожидалось положительное число", i, v)
			}
		}
	})

	t.Run("different calls produce different sequences", func(t *testing.T) {
		a := generateRandomElements(100)
		b := generateRandomElements(100)
		if reflect.DeepEqual(a, b) {
			t.Error("два вызова с одинаковым size должны давать разные последовательности")
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice returns zero", func(t *testing.T) {
		result := maximum(nil)
		if result != 0 {
			t.Errorf("ожидалось 0 для nil, получено %d", result)
		}
		result = maximum([]int{})
		if result != 0 {
			t.Errorf("ожидалось 0 для пустого слайса, получено %d", result)
		}
	})

	t.Run("single element returns that element", func(t *testing.T) {
		data := []int{42}
		result := maximum(data)
		if result != 42 {
			t.Errorf("ожидалось 42, получено %d", result)
		}
	})

	t.Run("finds maximum in slice", func(t *testing.T) {
		data := []int{3, 7, 2, 9, 1, 5}
		result := maximum(data)
		if result != 9 {
			t.Errorf("ожидалось 9, получено %d", result)
		}
	})

	t.Run("maximum at beginning", func(t *testing.T) {
		data := []int{100, 1, 2, 3}
		result := maximum(data)
		if result != 100 {
			t.Errorf("ожидалось 100, получено %d", result)
		}
	})

	t.Run("maximum at end", func(t *testing.T) {
		data := []int{1, 2, 3, 100}
		result := maximum(data)
		if result != 100 {
			t.Errorf("ожидалось 100, получено %d", result)
		}
	})

	t.Run("all elements equal", func(t *testing.T) {
		data := []int{5, 5, 5, 5}
		result := maximum(data)
		if result != 5 {
			t.Errorf("ожидалось 5, получено %d", result)
		}
	})

	t.Run("large values", func(t *testing.T) {
		data := []int{1, math.MaxInt - 1, 100}
		result := maximum(data)
		if result != math.MaxInt-1 {
			t.Errorf("ожидалось %d, получено %d", math.MaxInt-1, result)
		}
	})
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
	}{
		{"10 elements, max at end", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		{"10 elements, max at start", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}},
		{"single element", []int{100}},
		{"7 elements, not divisible by 8", []int{1, 2, 3, 4, 5, 6, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			want := maximum(tt.data)
			if got != want {
				t.Errorf("maxChunks() = %d, maximum() = %d", got, want)
			}
		})
	}
}
