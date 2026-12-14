package pm

import "testing"

func TestRecursiveVMLimit(t *testing.T) {
	// Start near the limit so both recursive instructions run in just three frames.
	program := []inst{
		{OpCode: opSplit, Operand1: 1, Operand2: 2},
		{OpCode: opSave, Operand1: 0},
		{OpCode: opMatch},
	}
	if ok, _, _ := recursiveVM(nil, program, 0, 0, maxRecursionLevel-3); !ok {
		t.Fatal("expected a match at the recursion limit")
	}

	// Find recovers *Error and returns it to the caller.
	defer func() {
		got := recover()
		if err, ok := got.(*Error); !ok || err.Message != "pattern/input too complex" {
			t.Fatalf("expected pattern complexity error beyond the recursion limit, got %v", got)
		}
	}()
	recursiveVM(nil, program, 0, 0, maxRecursionLevel-2)
}
