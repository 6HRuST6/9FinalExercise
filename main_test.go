package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Пишите тесты в этом файле

func Test_generateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{
			name: "zero",
			size: 0,
		},
		{
			name: "small",
			size: 10,
		},
		{
			name: "large",
			size: 100_000_000,
		},
		{
			name: "largest",
			size: 200_000_000,
		},
	}
	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if tt.size <= 0 || tt.size > 100_000_000 {
				require.Nil(t, got, "expected nil for too large size")
				return

			}
			require.NotNil(t, got)
			assert.Len(t, got, tt.size)

		})
	}
}

func Test_maximum(t *testing.T) {
	tests := []struct {
		name string
		size int
		max  int
	}{
		{
			name: "empty slice",
			size: 0,
			max:  0,
		},
		{
			name: "max at start",
			size: 100_000,
			max:  10,
		},
		{
			name: "max in middle",
			size: 100_000,
			max:  10,
		},
		{
			name: "max at end",
			size: 100_000,
			max:  10,
		},
		{
			name: "ALL 1",
			size: 100_000,
			max:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.size == 0 {
				got := maximum([]int{})
				assert.Equal(t, tt.max, got)
				return
			}
			//data := generateRandomElements(tt.size)
			data := make([]int, tt.size) // тут я не знаю как лучше просто заполнить слайз числами и положить максимум в нужное место или использовать generateRandomElements

			for i := 0; i < tt.size; i++ {
				data[i] = i % 10
			}

			switch tt.name {
			case "max at start":
				data[0] = tt.max
			case "max in middle":
				data[tt.size/2] = tt.max
			case "max at end":
				data[tt.size-1] = tt.max
			case "ALL 1":
				for i := 0; i < tt.size; i++ {
					data[i] = 1
				}
			default:
				require.Fail(t, "unknown test case name")
			}

			got := maximum(data)

			assert.Equal(t, tt.max, got)

		})
	}
}

func Test_maxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "len less than chunks",
			data: []int{1, 9, 3}, // len=3 < 8
			want: 9,
		},
		{
			name: "max at start large",
			data: func() []int {
				n := 100_000
				a := make([]int, n)
				for i := range a {
					a[i] = i % 10
				}
				a[0] = 10
				return a
			}(),
			want: 10,
		},
		{
			name: "max in middle large",
			data: func() []int {
				n := 100_000
				a := make([]int, n)
				for i := range a {
					a[i] = i % 10
				}
				a[n/2] = 10
				return a
			}(),
			want: 10,
		},
		{
			name: "max at end large",
			data: func() []int {
				n := 100_000
				a := make([]int, n)
				for i := range a {
					a[i] = i % 10
				}
				a[n-1] = 10
				return a
			}(),
			want: 10,
		},
		{
			name: "all 1",
			data: func() []int {
				n := 100_000
				a := make([]int, n)
				for i := range a {
					a[i] = 1
				}

				return a
			}(),
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_maxChunks_equals_maximum(t *testing.T) {
	sizes := []int{
		-1,
		0,
		1,
		7,
		8,
		100,
		1_000,
		1_000_003,
		100_000_000,
		200_000_000,
	}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			sl := generateRandomElements(size)

			want := maximum(sl)
			got := maxChunks(sl)

			assert.Equal(t, got, want)
		})
	}
}
