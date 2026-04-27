package strings_test

import (
	"bufio"
	"bytes"
	s "strings"
	"testing"

	"github.com/rabbit-backend/resp/strings"
)

func getString(t *testing.T, v any) string {
	str, ok := v.(string)
	if !ok {
		t.Fatalf("expected string, got %T", v)
	}
	return str
}

func TestSimpleStringWithTrailingData(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	input := "+OK\r\n+NEXT\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	result, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getString(t, result.Value()) != "OK" {
		t.Errorf("expected OK, got %v", result.Value())
	}
}

func TestSimpleStringLongInput(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	longStr := "+" + s.Repeat("A", 10000) + "\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(longStr)))

	if err != nil {
		t.Fatal(err)
	}

	if len(getString(t, result.Value())) != 10000 {
		t.Errorf("expected length 10000, got %d", len(getString(t, result.Value())))
	}
}

func TestSimpleStringSpecialCharacters(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	input := "+Hello:World 123 !@#\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))

	if err != nil {
		t.Fatal(err)
	}

	expected := "Hello:World 123 !@#"
	if getString(t, result.Value()) != expected {
		t.Errorf("expected %s, got %v", expected, result.Value())
	}
}

func TestSimpleStringMissingPrefix(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("OK\r\n")))
	if err == nil {
		t.Error("expected error for missing '+' prefix")
	}
}

func TestSimpleStringOnlyCRLF(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("+\r\n")))
	if err != nil {
		t.Fatal(err)
	}

	if getString(t, result.Value()) != "" {
		t.Errorf("expected empty string, got %v", result.Value())
	}
}

func TestSimpleStringEmbeddedCRLF(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	inputs := []string{
		"+Hello\rWorld\r\n",
		"+Hello\nWorld\r\n",
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestSimpleStringSequentialParse(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	input := "+ONE\r\n+TWO\r\n"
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

func TestSimpleStringUnexpectedEOF(t *testing.T) {
	parser := strings.NewSimpleStringParser()

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString("+OK")))
	if err == nil {
		t.Error("expected error due to missing CRLF")
	}
}
