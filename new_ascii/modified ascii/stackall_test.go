package main

import (
	"reflect"
	"testing"
)

func TestStackAll_EmptyInput(t *testing.T) {
	got := StackAll([][]string{})

	if got == nil {
		t.Error("StackAll must not return nil for empty input")
	}

	if len(got) != 0 {
		t.Errorf("expected empty slice, got %v", got)
	}
}

func TestStackAll_SingleBlock(t *testing.T) {
	block := rows("a", "b", "c", "d", "e", "f", "g", "h")

	got := StackAll([][]string{block})

	if !reflect.DeepEqual(got, block) {
		t.Errorf(
			"StackAll with one block must equal that block: got %v",
			got,
		)
	}
}

func TestStackAll_ThreeBlocks(t *testing.T) {
	a := rows("A1", "A2")
	b := rows("B1", "B2")
	c := rows("C1", "C2")

	got := StackAll([][]string{a, b, c})

	want := rows(
		"A1",
		"A2",
		"B1",
		"B2",
		"C1",
		"C2",
	)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStackAll_TotalLengthIsSum(t *testing.T) {
	blocks := [][]string{
		rows("a", "b", "c", "d", "e", "f", "g", "h"),
		rows("1", "2", "3", "4", "5", "6", "7", "8"),
		rows("x", "y", "z", "w", "v", "u", "t", "s"),
	}

	got := StackAll(blocks)

	if len(got) != 24 {
		t.Errorf(
			"expected 24 rows (3 × 8), got %d",
			len(got),
		)
	}
}

func TestStackAll_OrderPreserved(t *testing.T) {
	blocks := [][]string{
		rows("FIRST"),
		rows("SECOND"),
		rows("THIRD"),
	}

	got := StackAll(blocks)

	if got[0] != "FIRST" ||
		got[1] != "SECOND" ||
		got[2] != "THIRD" {
		t.Errorf(
			"block order not preserved: got %v",
			got,
		)
	}
}

func TestStackAll_NilInput(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf(
				"StackAll panicked on nil input: %v",
				r,
			)
		}
	}()

	got := StackAll(nil)

	if got == nil {
		t.Error(
			"must return non-nil slice even for nil input",
		)
	}
}
