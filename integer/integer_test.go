package integer_test

import (
	"bufio"
	"bytes"
	s "strings"
	"testing"

	"github.com/rabbit-backend/resp/integer"
)

func getInt(t *testing.T, v any) int {
	i, ok := v.(int)
	if !ok {
		t.Fatalf("expected int, got %T", v)
	}
	return i
}

func TestIntegerBasic(t *testing.T) {
	parser := integer.NewIntegerParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(":100\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, result.Value()) != 100 {
		t.Errorf("expected 100, got %v", result.Value())
	}
}

func TestIntegerNegative(t *testing.T) {
	parser := integer.NewIntegerParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(":-42\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, result.Value()) != -42 {
		t.Errorf("expected -42, got %v", result.Value())
	}
}

func TestIntegerPositiveSign(t *testing.T) {
	parser := integer.NewIntegerParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(":+42\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, result.Value()) != 42 {
		t.Errorf("expected 42, got %v", result.Value())
	}
}

func TestIntegerZero(t *testing.T) {
	parser := integer.NewIntegerParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(":0\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, result.Value()) != 0 {
		t.Errorf("expected 0, got %v", result.Value())
	}
}

func TestIntegerLargeNumber(t *testing.T) {
	parser := integer.NewIntegerParser()

	input := ":" + s.Repeat("9", 10) + "\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, result.Value()) == 0 {
		t.Errorf("expected non-zero large number, got %v", result.Value())
	}
}

func TestIntegerSequentialParse(t *testing.T) {
	parser := integer.NewIntegerParser()

	input := ":1\r\n:2\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	first, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	second, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, first.Value()) != 1 || getInt(t, second.Value()) != 2 {
		t.Errorf("unexpected results: %v, %v", first.Value(), second.Value())
	}
}

func TestIntegerWithTrailingData(t *testing.T) {
	parser := integer.NewIntegerParser()

	input := ":10\r\n:20\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	result, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getInt(t, result.Value()) != 10 {
		t.Errorf("expected 10, got %v", result.Value())
	}
}

func TestIntegerMissingPrefix(t *testing.T) {
	parser := integer.NewIntegerParser()

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("100\r\n")))
	if err == nil {
		t.Error("expected error for missing ':' prefix")
	}
}

func TestIntegerInvalidPrefix(t *testing.T) {
	parser := integer.NewIntegerParser()

	inputs := []string{
		"+100\r\n",
		"-100\r\n",
		"$100\r\n",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestIntegerInvalidCharacters(t *testing.T) {
	parser := integer.NewIntegerParser()

	inputs := []string{
		":12a\r\n",  // invalid char
		":1 2\r\n",  // space inside number
		":++10\r\n", // double sign
		":--10\r\n", // double sign
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestIntegerEmbeddedCRLF(t *testing.T) {
	parser := integer.NewIntegerParser()

	inputs := []string{
		":12\r34\r\n",
		":12\n34\r\n",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestIntegerUnexpectedEOF(t *testing.T) {
	parser := integer.NewIntegerParser()

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(":100")))
	if err == nil {
		t.Error("expected error due to missing CRLF")
	}
}

func TestIntegerIncompleteSequences(t *testing.T) {
	parser := integer.NewIntegerParser()

	inputs := []string{
		":",
		":-",
		":+\r",
		":123\r",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}
