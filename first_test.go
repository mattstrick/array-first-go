package arrayfirst

import (
	"reflect"
	"testing"
)

func TestFirst(t *testing.T) {
	arr := []string{"a", "b", "c", "d", "e", "f"}
	got, ok := First(arr)
	if !ok || got != "a" {
		t.Errorf("First(%v) = %q, %v; want \"a\", true", arr, got, ok)
	}
}

func TestFirstEmpty(t *testing.T) {
	_, ok := First([]string{})
	if ok {
		t.Error("First([]) should return false")
	}
}

func TestFirstN(t *testing.T) {
	arr := []string{"a", "b", "c", "d", "e", "f"}
	got, ok := FirstN(arr, 3)
	if !ok || !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("FirstN(%v, 3) = %v, %v", arr, got, ok)
	}
}

func TestFirstNOne(t *testing.T) {
	arr := []string{"a", "b", "c"}
	got, ok := FirstN(arr, 1)
	if !ok || !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("FirstN(..., 1) = %v, %v", got, ok)
	}
}
