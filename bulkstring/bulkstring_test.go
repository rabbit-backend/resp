package bulkstring_test

import (
	"bufio"
	"bytes"
	"testing"

	strings "github.com/rabbit-backend/resp/bulkstring" // adjust if package name differs
	"github.com/rabbit-backend/resp/common"
)

func getBulk(t *testing.T, v any) *common.BulkString {
	b, ok := v.(*common.BulkString)
	if !ok {
		t.Fatalf("expected *BulkString, got %T", v)
	}
	return b
}

func TestBulkStringBasic(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$5\r\nhello\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	b := getBulk(t, result.Value())

	if b.Len() != 5 || b.Value() != "hello" {
		t.Errorf("expected (5, hello), got (%d, %s)", b.Len(), b.Value())
	}
}

func TestBulkStringEmpty(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$0\r\n\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	b := getBulk(t, result.Value())

	if b.Len() != 0 || b.Value() != "" {
		t.Errorf("expected empty bulk string, got (%d, %s)", b.Len(), b.Value())
	}
}

func TestBulkStringBinaryData(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$4\r\n\x00\x01\x02\x03\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	b := getBulk(t, result.Value())

	if b.Len() != 4 || len(b.Value()) != 4 {
		t.Errorf("expected length 4, got %d", b.Len())
	}
}

func TestBulkStringWithSpaces(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$11\r\nhello world\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	b := getBulk(t, result.Value())

	if b.Value() != "hello world" {
		t.Errorf("expected 'hello world', got %s", b.Value())
	}
}

func TestBulkStringSequentialParse(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$3\r\none\r\n$3\r\ntwo\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	first, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	second, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getBulk(t, first.Value()).Value() != "one" ||
		getBulk(t, second.Value()).Value() != "two" {
		t.Errorf("unexpected results")
	}
}

func TestBulkStringWithTrailingData(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$3\r\nabc\r\n$3\r\ndef\r\n"
	reader := bufio.NewReader(bytes.NewBufferString(input))

	result, err := parser.Parse(reader)
	if err != nil {
		t.Fatal(err)
	}

	if getBulk(t, result.Value()).Value() != "abc" {
		t.Errorf("expected abc")
	}
}

func TestBulkStringInvalidLength(t *testing.T) {
	parser := strings.NewBulkStringParser()

	inputs := []string{
		"$-2\r\n",  // invalid negative (only -1 allowed)
		"$abc\r\n", // not a number
		"$\r\n",    // missing number
	}

	for _, input := range inputs {
		_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
		if err == nil {
			t.Errorf("expected error for input: %q", input)
		}
	}
}

func TestBulkStringLengthMismatch(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$5\r\nabc\r\n" // length says 5 but only 3 bytes

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err == nil {
		t.Error("expected error due to length mismatch")
	}
}

func TestBulkStringInvalidTermination(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$3\r\nabc\n" // missing \r\n

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err == nil {
		t.Error("expected error due to invalid termination")
	}
}

func TestBulkStringUnexpectedEOF(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$5\r\nhel" // incomplete data

	_, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err == nil {
		t.Error("expected EOF error")
	}
}

func TestBulkStringNull(t *testing.T) {
	parser := strings.NewBulkStringParser()

	input := "$-1\r\n"
	result, err := parser.Parse(bufio.NewReader(bytes.NewBufferString(input)))
	if err != nil {
		t.Fatal(err)
	}

	s := getBulk(t, result.Value())
	if !s.IsNull() {
		t.Errorf("expected null bulk string")
	}
}
