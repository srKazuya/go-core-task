package main

import (
	"testing"
)

func TestNewAdd(t *testing.T) {
	m := NewStringIntMap(10)

	m.Add("key1", 100)
	val, exists := m.Get("key1")
	if !exists || val != 100 {
		t.Errorf("Expected key1=100, got %d, exists=%v", val, exists)
	}

	m.Add("key1", 200)
	val, exists = m.Get("key1")
	if !exists || val != 200 {
		t.Errorf("Expected key1=200 after update, got %d", val)
	}
}

func TestNewRemove(t *testing.T) {
	m := NewStringIntMap(10)

	m.Add("key1", 100)

	if !m.Exists("key1") {
		t.Errorf("Expected key1 to exist after Add")
	}

	m.Remove("key1")

	if m.Exists("key1") {
		t.Errorf("Expected key1 to not exist after Remove")
	}

	m.Remove("nonexistent")
}

func TestNewCopy(t *testing.T) {
	m := NewStringIntMap(10)

	m.Add("apple", 1)
	m.Add("banana", 2)
	m.Add("cherry", 3)

	copied := m.Copy()

	if len(copied) != 3 {
		t.Errorf("Expected 3 elements in copy, got %d", len(copied))
	}

	if copied["apple"] != 1 || copied["banana"] != 2 || copied["cherry"] != 3 {
		t.Errorf("Copied values don't match: %v", copied)
	}

	m.Add("date", 4)
	if _, exists := copied["date"]; exists {
		t.Errorf("Original map changes should not affect copy")
	}
}

func TestNewExists(t *testing.T) {
	m := NewStringIntMap(10)

	m.Add("exist", 50)

	if !m.Exists("exist") {
		t.Errorf("Expected 'exist' to exist")
	}

	if m.Exists("nonexistent") {
		t.Errorf("Expected 'nonexistent' to not exist")
	}
}

func TestNewGet(t *testing.T) {
	m := NewStringIntMap(10)

	m.Add("test", 42)

	val, exists := m.Get("test")
	if !exists || val != 42 {
		t.Errorf("Expected Get('test')=(42, true), got (%d, %v)", val, exists)
	}

	val, exists = m.Get("missing")
	if exists || val != 0 {
		t.Errorf("Expected Get('missing')=(0, false), got (%d, %v)", val, exists)
	}
}
