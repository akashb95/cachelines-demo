package main

import (
	"testing"
)

func BenchmarkRowMajor(b *testing.B) {
	m := newMatrix(100, 100)
	setRandomisedMatrixValues(m)
	// fmt.Println(m)
	for b.Loop() {
		rowMajorTraversal(m)
	}
}

func BenchmarkColMajor(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	// fmt.Println(m)
	for b.Loop() {
		colMajorTraversal(m)
	}
}

func BenchmarkWriteRowMajorNoConcurrency(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesRowMajor(m)
	}
}

func BenchmarkWriteRowMajor_2_Workers(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesConcurrentlyRowMajor(m, 2)
	}
}

func BenchmarkWriteRowMajor_5_Workers(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesConcurrentlyRowMajor(m, 5)
	}
}

func BenchmarkWriteRowMajor_10_Workers(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesConcurrentlyRowMajor(m, 10)
	}
}

func BenchmarkWriteColMajorNoConcurrency(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesColMajor(m)
	}
}

func BenchmarkWriteColMajor_2_Workers(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesConcurrentlyColMajor(m, 2)
	}
}

func BenchmarkWriteColMajor_5_Workers(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesConcurrentlyColMajor(m, 5)
	}
}

func BenchmarkWriteColMajor_10_Workers(b *testing.B) {
	m := newMatrix(1000, 1000)
	setRandomisedMatrixValues(m)
	for b.Loop() {
		writeMatrixValuesConcurrentlyColMajor(m, 10)
	}
}
