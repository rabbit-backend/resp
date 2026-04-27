package integer

import (
	"bufio"
	"errors"
	"math"

	"github.com/rabbit-backend/resp/common"
)

type integerParserState byte

const (
	INTEGER_Q0 integerParserState = 0 // initial state
	INTEGER_Q1 integerParserState = 1
	INTEGER_Q2 integerParserState = 2
	INTEGER_Q3 integerParserState = 3
	INTEGER_Q4 integerParserState = 4
	INTEGER_Q5 integerParserState = 5
	INTEGER_Q6 integerParserState = 6
	INTEGER_Q7 integerParserState = 7
)

type IntegerParser struct {
	state     integerParserState
	collector *IntegerCollector
}

type IntegerCollector struct {
	sign  int
	value int
}

func (c *IntegerCollector) Collect(token byte) {
	c.value = (10 * c.value) + int(token-'0')
}

func (c *IntegerCollector) Value() *common.RespValue {
	return common.NewRespValue(common.TYPE_INTEGER, c.value*c.sign)
}

func NewIntegerParser() *IntegerParser {
	return &IntegerParser{
		state: INTEGER_Q0,
		collector: &IntegerCollector{
			sign:  1,
			value: 0,
		},
	}
}

func (p *IntegerParser) reset() {
	p.state = INTEGER_Q0
	p.collector = &IntegerCollector{
		sign:  1,
		value: 0,
	}
}

func isDigit(token byte) bool {
	return token >= '0' && token <= '9'
}

func isOverflow(token byte, value int) bool {
	d := int(token - '0')

	if value > (math.MaxInt-d)/10 {
		return true
	}

	return false
}

// state transistion function
func (p *IntegerParser) Next(token byte) {
	switch p.state {
	case INTEGER_Q0:
		switch token {
		case ':':
			p.state = INTEGER_Q1
		default:
			p.state = INTEGER_Q7
		}
	case INTEGER_Q1:
		switch token {
		case '+':
			p.state = INTEGER_Q2
			p.collector.sign = 1
		case '-':
			p.state = INTEGER_Q3
			p.collector.sign = -1
		case ':', '\r', '\n':
			p.state = INTEGER_Q7
		default:
			if !isDigit(token) || isOverflow(token, p.collector.value) {
				p.state = INTEGER_Q7
			} else {
				p.state = INTEGER_Q4
				p.collector.Collect(token) // collect digit
			}
		}
	case INTEGER_Q2, INTEGER_Q3:
		switch token {
		case ':', '+', '-', '\r', '\n':
			p.state = INTEGER_Q7
		default:
			if !isDigit(token) || isOverflow(token, p.collector.value) {
				p.state = INTEGER_Q7
			} else {
				p.state = INTEGER_Q4
				p.collector.Collect(token) // collect digit
			}
		}
	case INTEGER_Q4:
		switch token {
		case ':', '+', '-', '\n':
			p.state = INTEGER_Q7
		case '\r':
			p.state = INTEGER_Q5
		default:
			if !isDigit(token) || isOverflow(token, p.collector.value) {
				p.state = INTEGER_Q7
			} else {
				p.state = INTEGER_Q4
				p.collector.Collect(token) // collect digit
			}
		}
	case INTEGER_Q5:
		switch token {
		case '\n':
			p.state = INTEGER_Q6
		default:
			p.state = INTEGER_Q7
		}
	case INTEGER_Q6:
		p.state = INTEGER_Q7
	case INTEGER_Q7:
		p.state = INTEGER_Q7
	}
}

func (p *IntegerParser) Parse(r *bufio.Reader) (*common.RespValue, error) {
	p.reset()
	defer p.reset()

	token, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	p.Next(token)
	for {
		if p.state == INTEGER_Q6 {
			break
		}

		if p.state == INTEGER_Q7 {
			return nil, errors.New("invalid integer")
		}

		token, err = r.ReadByte()
		if err != nil {
			return nil, err
		}

		p.Next(token)
	}

	return p.collector.Value(), nil
}
