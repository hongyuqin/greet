package main

import "testing"

func TestAdd(t *testing.T) {
	got := add(2, 3)
	want := 5

	if got != want {
		t.Fatalf("add(2, 3) = %d, want %d", got, want)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := divide(10, 0)
	if err == nil {
		t.Fatal("divide(10, 0) should return an error")
	}
}

func TestSumConcurrently(t *testing.T) {
	got := sumConcurrently([]int{1, 2, 3})
	want := 14

	if got != want {
		t.Fatalf("sumConcurrently() = %d, want %d", got, want)
	}
}
