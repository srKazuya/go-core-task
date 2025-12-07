package main

import (
	"reflect"
	"testing"
)

func TestSliceExample(t *testing.T) {
	exp := []int{2, 4, 6, 8, 10}

	got := sliceExample([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	if !reflect.DeepEqual(got, exp) {
		t.Errorf("slice mismatch:\nexpected: %v\ngot:      %v", exp, got)
	}
}
func TestCopySlice(t *testing.T) {
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	got := copySlice(original)
	if !reflect.DeepEqual(got, original){
		t.Errorf("slice mismatch:\nexpected: %v\ngot:      %v", original, got)
	}

    if &original[0] == &got[0] {
        t.Error("same arrays")
    }
}
func TestRemoveElement(t *testing.T) {
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	exp := []int{1, 2, 4, 5, 6, 7, 8, 9, 10}

	got := removeElement(original, 2)
	if !reflect.DeepEqual(got, exp){
		t.Errorf("slice mismatch:\nexpected: %v\ngot:      %v", exp, got)
	}

}
func TestAddElements(t *testing.T) {
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	exp := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 2}

	got := addElements(original, 2)
	if !reflect.DeepEqual(got, exp){
		t.Errorf("slice mismatch:\nexpected: %v\ngot:      %v", exp, got)
	}
}
