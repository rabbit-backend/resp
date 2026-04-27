package strings

import (
	"bufio"
	"errors"

	"github.com/rabbit-backend/resp/common"
)

type stringParserState byte

const (
	SIMPLE_STRING_Q0 stringParserState = 0 // initial state
	SIMPLE_STRING_Q1 stringParserState = 1
	SIMPLE_STRING_Q2 stringParserState = 2
	SIMPLE_STRING_Q3 stringParserState = 3
	SIMPLE_STRING_Q4 stringParserState = 4
)

type SimpleStringParser struct {
	state     stringParserState
	collector common.Collector
}

type StringCollector struct {
	buf []byte
}

func (c *StringCollector) Collect(token byte) {
	c.buf = append(c.buf, token)
}

func (c *StringCollector) Value() *common.RespValue {
	return common.NewRespValue(common.TYPE_SIMPLE_STRING, string(c.buf))
}

func NewSimpleStringParser() *SimpleStringParser {
	return &SimpleStringParser{
		state: SIMPLE_STRING_Q0,
		collector: &StringCollector{
			buf: make([]byte, 0),
		},
	}
}

func (p *SimpleStringParser) reset() {
	p.state = SIMPLE_STRING_Q0
	p.collector = &StringCollector{
		buf: make([]byte, 0),
	}
}

// state transastion function
func (p *SimpleStringParser) Next(token byte) {
	switch p.state {
	case SIMPLE_STRING_Q0:
		switch token {
		case '+':
			p.state = SIMPLE_STRING_Q1
		default:
			p.state = SIMPLE_STRING_Q4
		}
	case SIMPLE_STRING_Q1:
		switch token {
		case '\r':
			p.state = SIMPLE_STRING_Q2
		case '+', '\n':
			p.state = SIMPLE_STRING_Q4
		default:
			p.state = SIMPLE_STRING_Q1
			p.collector.Collect(token)
		}
	case SIMPLE_STRING_Q2:
		switch token {
		case '\n':
			p.state = SIMPLE_STRING_Q3
		default:
			p.state = SIMPLE_STRING_Q4
		}
	case SIMPLE_STRING_Q3:
		p.state = SIMPLE_STRING_Q4
	case SIMPLE_STRING_Q4:
		p.state = SIMPLE_STRING_Q4
	}
}

func (p *SimpleStringParser) Parse(r *bufio.Reader) (*common.RespValue, error) {
	p.reset()
	defer p.reset()

	token, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	p.Next(token)
	for {
		if p.state == SIMPLE_STRING_Q3 {
			break
		}

		if p.state == SIMPLE_STRING_Q4 {
			return nil, errors.New("invalid string")
		}

		// advance to next state
		token, err = r.ReadByte()
		if err != nil {
			return nil, err
		}

		p.Next(token)
	}

	return p.collector.Value(), nil
}
