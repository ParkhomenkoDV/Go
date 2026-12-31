package utils

import "testing"

// ============================================================
// Benchmarks для Any
// ============================================================

func BenchmarkAny_1elem_True(b *testing.B) {
	for b.Loop() {
		_ = Any(true)
	}
}

func BenchmarkAny_1elem_False(b *testing.B) {
	for b.Loop() {
		_ = Any(false)
	}
}

func BenchmarkAny_Empty(b *testing.B) {
	for b.Loop() {
		_ = Any()
	}
}

func BenchmarkAny_3elem_TrueFirst(b *testing.B) {
	for b.Loop() {
		_ = Any(true, false, false)
	}
}

func BenchmarkAny_3elem_TrueLast(b *testing.B) {
	for b.Loop() {
		_ = Any(false, false, true)
	}
}

func BenchmarkAny_3elem_AllFalse(b *testing.B) {
	for b.Loop() {
		_ = Any(false, false, false)
	}
}

// ============================================================
// Benchmarks для All
// ============================================================

func BenchmarkAll_1elem_True(b *testing.B) {
	for b.Loop() {
		_ = All(true)
	}
}

func BenchmarkAll_1elem_False(b *testing.B) {
	for b.Loop() {
		_ = All(false)
	}
}

func BenchmarkAll_Empty(b *testing.B) {
	for b.Loop() {
		_ = All()
	}
}

func BenchmarkAll_3elem_AllTrue(b *testing.B) {
	for b.Loop() {
		_ = All(true, true, true)
	}
}

func BenchmarkAll_3elem_FalseFirst(b *testing.B) {
	for b.Loop() {
		_ = All(false, true, true)
	}
}

func BenchmarkAll_3elem_FalseLast(b *testing.B) {
	for b.Loop() {
		_ = All(true, true, false)
	}
}
