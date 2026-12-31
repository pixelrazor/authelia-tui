package logging

import (
	"slices"
	"testing"
)

func TestRingBufferWrapAndClear(t *testing.T) {
	rb := NewRingBuffer(3)
	if _, err := rb.Write([]byte("one\ntwo\n")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if _, err := rb.Write([]byte("three\nfour\npart")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	want := []string{"two", "three", "four", "part"}
	if got := rb.Lines(); !slices.Equal(got, want) {
		t.Fatalf("Lines() = %v, want %v", got, want)
	}
	if rb.Len() != 4 {
		t.Fatalf("Len() = %d, want 4", rb.Len())
	}
	rb.Clear()
	if rb.Len() != 0 || len(rb.Lines()) != 0 {
		t.Fatalf("expected empty buffer after Clear")
	}
}
