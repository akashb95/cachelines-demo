package main

import (
	"math/rand"
	"sync"
)

func main() {

}

func rowMajorTraversal(matrix [][]int) {
	for _, row := range matrix {
		for _, num := range row {
			_ = num
		}
	}
}

func colMajorTraversal(matrix [][]int) {
	for c := range len(matrix[0]) {
		for r := range len(matrix) {
			// fmt.Println(matrix[r][c])
			_ = matrix[r][c]
		}
	}
}

// newMatrix returns a zero-matrix of the given dimensions.
func newMatrix(rows, cols int) [][]int {
	if rows < 1 || cols < 1 {
		panic("invalid matrix dims")
	}

	matrix := make([][]int, 0, rows)

	for range rows {
		matrix = append(matrix, make([]int, cols))
	}

	return matrix
}

func setRandomisedMatrixValues(matrix [][]int) {
	numCols := len(matrix[0])
	for r := range len(matrix) {
		for c := range numCols {
			matrix[r][c] = rand.Int()
		}
	}
}

func writeMatrixValuesRowMajor(matrix [][]int) {
	numCols := len(matrix[0])
	for r := range matrix {
		for c := range numCols {
			matrix[r][c] = concatenateInt(c, r)
		}
	}
}

func writeMatrixValuesConcurrentlyRowMajor(matrix [][]int, workers int) {
	if workers >= len(matrix) {
		panic("workers must be < len(matrix)")
	}

	numCols := len(matrix[0])
	step := len(matrix) / workers
	var wg sync.WaitGroup

	for start := 0; start < len(matrix); start += step {
		wg.Add(1)
		go func(matrix [][]int, start, end int) {
			defer wg.Done()
			for r := start; r < end; r++ {
				for c := range numCols {
					matrix[r][c] = concatenateInt(c, r)
				}
			}
		}(matrix, start, step)

	}

	wg.Wait()
}

func writeMatrixValuesColMajor(matrix [][]int) {
	for c := range matrix[0] {
		for r := range matrix {
			matrix[r][c] = concatenateInt(c, r)
		}
	}
}

func writeMatrixValuesConcurrentlyColMajor(matrix [][]int, workers int) {
	if workers >= len(matrix) {
		panic("workers must be < len(matrix)")
	}

	numRows := len(matrix)
	step := len(matrix) / workers
	var wg sync.WaitGroup

	for start := 0; start < len(matrix); start += step {
		wg.Add(1)
		go func(matrix [][]int, start, end int) {
			defer wg.Done()
			for c := start; c < end; c++ {
				for r := range numRows {
					matrix[r][c] = concatenateInt(c, r)
				}
			}
		}(matrix, start, step)

	}

	wg.Wait()
}

func concatenateInt(n, to int) int {
	return 10*to + n
}
