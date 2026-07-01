package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	// обычный случай: длина совпадает и все числа положительные
	size := 1000
	data := generateRandomElements(size)
	if len(data) != size {
		t.Fatalf("ожидали длину %d, получили %d", size, len(data))
	}
	for i, v := range data {
		if v <= 0 {
			t.Errorf("элемент %d = %d, ожидали положительное число", i, v)
		}
	}

	// крайний случай: size = 0 → пустой слайс
	if got := generateRandomElements(0); len(got) != 0 {
		t.Errorf("для size=0 ожидали пустой слайс, получили длину %d", len(got))
	}

	// крайний случай: отрицательный size → пустой слайс, без паники
	if got := generateRandomElements(-5); len(got) != 0 {
		t.Errorf("для size<0 ожидали пустой слайс, получили длину %d", len(got))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"обычный слайс", []int{3, 7, 2, 9, 4}, 9},
		{"максимум в начале", []int{10, 1, 2}, 10},
		{"максимум в конце", []int{1, 2, 100}, 100},
		{"один элемент", []int{42}, 42},
		{"пустой слайс", []int{}, 0},
		{"nil слайс", nil, 0},
		{"одинаковые элементы", []int{5, 5, 5}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидали %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	// многопоточный поиск должен давать тот же результат, что и однопоточный
	data := generateRandomElements(10000)
	if got, want := maxChunks(data), maximum(data); got != want {
		t.Errorf("maxChunks = %d, а maximum = %d — должны совпадать", got, want)
	}

	// крайний случай: пустой слайс не паникует
	if got := maxChunks([]int{}); got != 0 {
		t.Errorf("для пустого слайса ожидали 0, получили %d", got)
	}
}
