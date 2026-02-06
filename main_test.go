package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	get := generateRandomElements(0)
	if len(get) != 0 {
		t.Error("Для размера 0 должен быть пустой слайс")
	}

	get = generateRandomElements(7)
	if len(get) != 7 {
		t.Error("Неверный размер слайса")
	}

	for _, v := range get {
		if v < 0 {
			t.Error("Не положительное число")
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		ch      []int
		maximum int
	}{
		{[]int{}, 0},
		{[]int{7, 6, 0}, 7},
		{[]int{4, 5, 8}, 8},
		{[]int{7, 7, 9}, 9},
		{[]int{2, 5, 6}, 6},
		{[]int{-9, -7, -1}, -1},
		{[]int{15, 23, 39, 42}, 42},
		{[]int{500, 100, 50}, 500},
	}

	for _, test := range tests {
		got := maximum(test.ch)
		if got != test.maximum {
			t.Errorf("Максимальное значение:%v = %d, ожидалось %d", test.ch, got, test.maximum)
		}
	}
}

func TestSameResult(t *testing.T) {
	testData := []int{14, 29, 37, 52, 68, 73, 81, 95, 12, 24}
	single := maximum(testData)
	multi := maxChunks(testData)
	if single != multi {
		t.Errorf("Разные результаты: однопоточный=%d, многопоточный=%d", single, multi)
	}

	negData := []int{-5, -12, -3, -8, -1}
	single = maximum(negData)
	multi = maxChunks(negData)
	if single != multi {
		t.Errorf("Разные результаты для отрицательных: %d vs %d", single, multi)
	}
}
