package errors

import (
	"bufio"
	"errors"

	"github.com/rabbit-backend/resp/common"
)

type errorParserState byte

const (
	SIMPLE_ERROR_Q0 errorParserState = 0 // initial state
	SIMPLE_ERROR_Q1 errorParserState = 1
	SIMPLE_ERROR_Q2 errorParserState = 2
	SIMPLE_ERROR_Q3 errorParserState = 3
	SIMPLE_ERROR_Q4 errorParserState = 4
)

type SimpleErrorParser struct {
	state     errorParserState
	collector common.Collector
}

type ErrorCollector struct {
	buf []byte
}

func (c *ErrorCollector) Collect(token byte) {
	c.buf = append(c.buf, token)
}

func (c *ErrorCollector) Value() *common.RespValue {
	return common.NewRespValue(common.TYPE_SIMPLE_ERROR, string(c.buf))
}

func NewSimpleErrorParser() *SimpleErrorParser {
	return &SimpleErrorParser{
		state: SIMPLE_ERROR_Q0,
		collector: &ErrorCollector{
			buf: make([]byte, 0),
		},
	}
}

func (p *SimpleErrorParser) reset() {
	p.state = SIMPLE_ERROR_Q0
	p.collector = &ErrorCollector{
		buf: make([]byte, 0),
	}
}

// state transition function
func (p *SimpleErrorParser) Next(token byte) {
	switch p.state {
	case SIMPLE_ERROR_Q0:
		switch token {
		case '-': // ✅ FIXED: error prefix
			p.state = SIMPLE_ERROR_Q1
		default:
			p.state = SIMPLE_ERROR_Q4
		}
	case SIMPLE_ERROR_Q1:
		switch token {
		case '\r':
			p.state = SIMPLE_ERROR_Q2
		case '-', '\n':
			p.state = SIMPLE_ERROR_Q4
		default:
			p.state = SIMPLE_ERROR_Q1
			p.collector.Collect(token)
		}
	case SIMPLE_ERROR_Q2:
		switch token {
		case '\n':
			p.state = SIMPLE_ERROR_Q3
		default:
			p.state = SIMPLE_ERROR_Q4
		}
	case SIMPLE_ERROR_Q3:
		p.state = SIMPLE_ERROR_Q4
	case SIMPLE_ERROR_Q4:
		p.state = SIMPLE_ERROR_Q4
	}
}

func (p *SimpleErrorParser) Parse(r *bufio.Reader) (*common.RespValue, error) {
	p.reset()
	defer p.reset()

	token, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	p.Next(token)
	for {
		if p.state == SIMPLE_ERROR_Q3 {
			break
		}

		if p.state == SIMPLE_ERROR_Q4 {
			return nil, errors.New("invalid error string")
		}

		token, err = r.ReadByte()
		if err != nil {
			return nil, err
		}

		p.Next(token)
	}

	return p.collector.Value(), nil
}
