package main

import (
	"testing"
)

func TestNewHash(t *testing.T) {
	expected := NewHash()

	got := NewHash()
	if got != expected {
		t.Errorf("hash mismatch:\nexpected: %x\ngot:      %x", expected, got)
	}
}
