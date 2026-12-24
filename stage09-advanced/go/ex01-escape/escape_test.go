package escape

import "testing"

func TestEscapeFunctions(t *testing.T) {
	if *EscapeReturnPointer() != 42 {
		t.Fatal("EscapeReturnPointer")
	}
	if EscapeToInterface() != 42 {
		t.Fatal("EscapeToInterface")
	}
	f := EscapeClosure()
	if f() != 1 || f() != 2 {
		t.Fatal("EscapeClosure")
	}
	if s := EscapeSlice(3); len(s) != 3 || s[0] != 1 {
		t.Fatal("EscapeSlice")
	}
	ch := make(chan *int, 1)
	EscapeChannel(ch)
	if *<-ch != 7 {
		t.Fatal("EscapeChannel")
	}
	if UseEscape() != "value=42" {
		t.Fatal("UseEscape")
	}
}

func TestStackFunctions(t *testing.T) {
	if StackValue() != 43 || StackArray()[0] != 1 || StackReadClosure() != 11 {
		t.Fatal("stack functions")
	}
	if StackLocalPointer() != 43 || StackSum([]int{1, 2, 3}) != 6 {
		t.Fatal("stack functions")
	}
}
