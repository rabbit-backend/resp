package arrays_test

import (
	"bufio"
	"bytes"
	"testing"

	"github.com/rabbit-backend/resp/arrays"
	"github.com/rabbit-backend/resp/common"
)

func getArray(t *testing.T, v any) *common.RespArray {
	a, ok := v.(*common.RespArray)
	if !ok {
		t.Fatalf("expected *RespArray, got %T", v)
	}
	return a
}

func TestArrayBasic(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*2\r\n+OK\r\n:42\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	arr := getArray(t, result.Value())

	if len(arr.Value()) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(arr.Value()))
	}

	if arr.Value()[0].Value() != "OK" {
		t.Errorf("expected OK, got %v", arr.Value()[0].Value())
	}

	if arr.Value()[1].Value() != 42 {
		t.Errorf("expected 42, got %v", arr.Value()[1].Value())
	}
}

func TestArrayWithBulkStrings(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*2\r\n$5\r\nHello\r\n$5\r\nWorld\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	arr := getArray(t, result.Value())

	if len(arr.Value()) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(arr.Value()))
	}

	if arr.Value()[0].Value().(*common.BulkString).Value() != "Hello" {
		t.Error("expected Hello")
	}

	if arr.Value()[1].Value().(*common.BulkString).Value() != "World" {
		t.Error("expected World")
	}
}

func TestNestedArrays(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*2\r\n*2\r\n:1\r\n:2\r\n*1\r\n+OK\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	arr := getArray(t, result.Value())

	if len(arr.Value()) != 2 {
		t.Fatalf("expected 2 elements")
	}

	nested := getArray(t, arr.Value()[0].Value())
	if nested.Value()[0].Value() != 1 || nested.Value()[1].Value() != 2 {
		t.Error("nested integer array mismatch")
	}
}

func TestEmptyAndNullArrays(t *testing.T) {
	parser := arrays.NewArrayParser()

	t.Run("Empty", func(t *testing.T) {
		input := "*0\r\n"
		result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err != nil {
			t.Fatal(err)
		}

		arr := getArray(t, result.Value())
		if len(arr.Value()) != 0 {
			t.Errorf("expected empty array")
		}
	})

	t.Run("Null", func(t *testing.T) {
		input := "*-1\r\n"
		result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err != nil {
			t.Fatal(err)
		}

		arr := getArray(t, result.Value())
		if !arr.IsNull() {
			t.Error("expected null array")
		}
	})
}

func TestArrayMixedTypes(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*4\r\n+OK\r\n:100\r\n$3\r\nhey\r\n-ERR\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	arr := getArray(t, result.Value())

	if len(arr.Value()) != 4 {
		t.Fatalf("expected 4 elements")
	}

	if arr.Value()[0].Value() != "OK" {
		t.Error("invalid simple string")
	}

	if arr.Value()[1].Value() != 100 {
		t.Error("invalid integer")
	}

	if arr.Value()[2].Value().(*common.BulkString).Value() != "hey" {
		t.Error("invalid bulk string")
	}

	if arr.Value()[3].Value() != "ERR" {
		t.Error("invalid error string")
	}
}

func TestSequentialArrayParsing(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*1\r\n+ONE\r\n*1\r\n+TWO\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	first, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	second, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	arr1 := getArray(t, first.Value())
	arr2 := getArray(t, second.Value())

	if arr1.Value()[0].Value() != "ONE" || arr2.Value()[0].Value() != "TWO" {
		t.Errorf("unexpected results")
	}
}

func TestInvalidArrays(t *testing.T) {
	parser := arrays.NewArrayParser()

	tests := []string{
		"*",                   // incomplete
		"*\r\n",               // missing length
		"*2\r\n+OK\r\n",       // missing second element
		"*x\r\n",              // invalid length
		"*2\r\n:1\r\nabc\r\n", // invalid element
		"*2\r\n$3\r\nab\r\n",  // wrong bulk length
	}

	for _, input := range tests {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestDeeplyNestedArray(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*1\r\n*1\r\n*1\r\n:42\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	level1 := getArray(t, result.Value())
	level2 := getArray(t, level1.Value()[0].Value())
	level3 := getArray(t, level2.Value()[0].Value())

	if level3.Value()[0].Value() != 42 {
		t.Error("deep nesting failed")
	}
}

func TestUnexpectedEOF(t *testing.T) {
	parser := arrays.NewArrayParser()

	input := "*2\r\n+OK\r\n"
	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))

	if err == nil {
		t.Error("expected EOF error")
	}
}
