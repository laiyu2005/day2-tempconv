package main

import "testing"

func TestCToF(t *testing.T) {
	got := CToF(0)
	want := 32.0
	if got != want {
		t.Errorf("CToF(0) = %f; want %f", got, want)
	}
}

func TestFToC(t *testing.T) {
	got := FToC(32)
	want := 0.0
	if got != want {
		t.Errorf("FToC(32) = %f; want %f", got, want)
	}
}
