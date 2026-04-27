package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size int
		want int
	}{
		{
			size: 0,
			want: 0,
		},
		{
			size: -5,
			want: 0,
		},
		{
			size: 1,
			want: 1,
		},
		{
			size: 10,
			want: 10,
		},
	}

	for _, tt := range tests {
		data := generateRandomElements(tt.size)

		require.Equal(t, tt.want, len(data))

		for _, v := range data {
			assert.Greater(t, v, 0)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{
			data: []int{},
			want: 0,
		},
		{
			data: nil,
			want: 0,
		},
		{
			data: []int{7},
			want: 7,
		},
		{
			data: []int{1, 5, 2, 9, 3},
			want: 9,
		},
		{
			data: []int{4, 4, 4, 4},
			want: 4,
		},
		{
			data: []int{10, 2, 3, 4},
			want: 10,
		},
		{
			data: []int{1, 2, 3, 10},
			want: 10,
		},
	}

	for _, v := range tests {
		actual := maximum(v.data)
		assert.Equal(t, v.want, actual)
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		data []int
		want int
	}{
		{[]int{}, 0},
		{nil, 0},
		{[]int{42}, 42},
		{[]int{3, 8, 1, 6}, 8},
		{[]int{1, 7, 3, 2, 10, 4, 6, 5}, 10},
		{[]int{1, 4, 2, 9, 7, 3, 11, 6, 8, 5, 10}, 11},
		{[]int{12, 45, 7, 89, 23, 90, 1, 3, 55, 67}, 90},
	}

	for _, v := range tests {
		actual := maxChunks(v.data)
		assert.Equal(t, v.want, actual)
	}
}
