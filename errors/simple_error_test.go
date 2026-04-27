package errors_test

import (
	"bufio"
	"bytes"
	s "strings"
	"testing"

	"github.com/rabbit-backend/resp/errors"
)

func getString(t *testing.T, v any) string {
	str, ok := v.(string)
	if !ok {
		t.Fatalf("expected string, got %T", v)
	}
	return str
}

func TestSimpleErrorBasic(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("-ERR\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getString(t, result.Value()) != "ERR" {
		t.Errorf("expected ERR, got %v", result.Value())
	}
}

func TestSimpleErrorMessage(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	input := "-Something went wrong\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	expected := "Something went wrong"
	if getString(t, result.Value()) != expected {
		t.Errorf("expected %s, got %v", expected, result.Value())
	}
}

func TestSimpleErrorEmpty(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("-\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getString(t, result.Value()) != "" {
		t.Errorf("expected empty string, got %v", result.Value())
	}
}

func TestSimpleErrorSpecialCharacters(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	input := "-ERR code:123 !@#\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	expected := "ERR code:123 !@#"
	if getString(t, result.Value()) != expected {
		t.Errorf("expected %s, got %v", expected, result.Value())
	}
}

func TestSimpleErrorLongInput(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	longStr := "-" + s.Repeat("E", 10000) + "\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(longStr)))
	if err != nil {
		t.Fatal(err)
	}

	if len(getString(t, result.Value())) != 10000 {
		t.Errorf("expected length 10000, got %d", len(getString(t, result.Value())))
	}
}

func TestSimpleErrorWithTrailingData(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	input := "-ERR\r\n-NEXT\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	first, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getString(t, first.Value()) != "ERR" {
		t.Errorf("expected ERR, got %v", first.Value())
	}
}

func TestSimpleErrorSequentialParse(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	input := "-ONE\r\n-TWO\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	first, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	second, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getString(t, first.Value()) != "ONE" || getString(t, second.Value()) != "TWO" {
		t.Errorf("unexpected results: %v, %v", first.Value(), second.Value())
	}
}

func TestSimpleErrorMissingPrefix(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("ERR\r\n")))
	if err == nil {
		t.Error("expected error for missing '-' prefix")
	}
}

func TestSimpleErrorInvalidPrefix(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	inputs := []string{
		"+ERR\r\n",
		":ERR\r\n",
		"$ERR\r\n",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestSimpleErrorEmbeddedCRLF(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	inputs := []string{
		"-Hello\rWorld\r\n",
		"-Hello\nWorld\r\n",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestSimpleErrorUnexpectedEOF(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("-ERR")))
	if err == nil {
		t.Error("expected error due to missing CRLF")
	}
}

func TestSimpleErrorIncompleteSequences(t *testing.T) {
	parser := errors.NewSimpleErrorParser()

	inputs := []string{
		"-",
		"-\r",
		"-ERR\r",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}
