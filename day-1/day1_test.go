package main

import (
	"slices"
	"testing"
)

func TestMostCommonProduct(t *testing.T) {
	input := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	want := 186276

	got := MostCommonProduct(input)
	if want != got {
		t.Errorf("wanted %d, got %d", want, got)
	}
}

func TestGetMostCommonIds(t *testing.T) {
	input := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	want := []int{57, 43, 76}

	got := GetMostCommonIds(input)
	if !slices.Equal(got, want) {
		t.Errorf("wanted %v, got %v", want, got)
	}
}

func TestLeastCommonProduct(t *testing.T) {
	input := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	want := 193050

	got := LeastCommonProduct(input)
	if want != got {
		t.Errorf("wanted %d, got %d", want, got)
	}
}

func TestGetLeastCommonIds(t *testing.T) {
	input := []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}
	want := []int{55, 45, 78}

	got := GetLeastCommonIds(input)
	if !slices.Equal(got, want) {
		t.Errorf("wanted %v, got %v", want, got)
	}
}
