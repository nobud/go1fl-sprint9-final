package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name        string
		size        int
		shouldEmpty bool
	}{
		{
			name:        "положительный размер",
			size:        5,
			shouldEmpty: false,
		},
		{
			name:        "размер 0",
			size:        0,
			shouldEmpty: true,
		},
		{
			name:        "отрицательный размер",
			size:        -10,
			shouldEmpty: true,
		},
		{
			name:        "размер 1",
			size:        1,
			shouldEmpty: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if tt.shouldEmpty {
				// Для size <= 0 должен быть пустой слайс
				assert.Empty(t, result, "Слайс должен быть пустым")
				assert.Len(t, result, 0, "Длина должна быть 0")
			} else {
				// Для size > 0 проверяем корректность
				assert.NotEmpty(t, result, "Слайс не должен быть пустым")
				assert.Len(t, result, tt.size, "Длина слайса должна быть равна size")
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "пустой слайс",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "слайс из одного элемента",
			input:    []int{42},
			expected: 42,
		},
		{
			name:     "положительные целые числа",
			input:    []int{1, 2, 3, 4, 5},
			expected: 5,
		},
		{
			name:     "одинаковые числа",
			input:    []int{7, 7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "нулевые значения",
			input:    []int{0, 0, 0, 0, 0},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)

			// Проверяем результат
			assert.Equal(t, tt.expected, result,
				"maximum(%v) = %d, ожидалось %d", tt.input, result, tt.expected)

			// Дополнительная проверка: если слайс не пустой, результат должен быть одним из элементов
			if len(tt.input) > 0 {
				assert.Contains(t, tt.input, result,
					"Результат %d должен быть одним из элементов слайса %v", result, tt.input)
			}
		})
	}
}
