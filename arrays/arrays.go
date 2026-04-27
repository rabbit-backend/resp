package arrays

import (
	"bufio"
	"errors"
	"math"

	"github.com/rabbit-backend/resp/bulkstring"
	"github.com/rabbit-backend/resp/common"
	ep "github.com/rabbit-backend/resp/errors"
	"github.com/rabbit-backend/resp/integer"
	"github.com/rabbit-backend/resp/strings"
)

type arrayParserState byte

const (
	ARRAY_Q0    arrayParserState = 0
	ARRAY_Q1    arrayParserState = 1
	ARRAY_Q2    arrayParserState = 2
	ARRAY_Q3    arrayParserState = 3
	ARRAY_Q4    arrayParserState = 4
	ARRAY_Q5    arrayParserState = 5
	ARRAY_NULL1 arrayParserState = 6
	ARRAY_NULL2 arrayParserState = 7
	ARRAY_ERROR arrayParserState = 8
)

type ArrayParser struct {
	state     arrayParserState
	collector *ArrayCollector

	simpleStringParser *strings.SimpleStringParser
	errorParser        *ep.SimpleErrorParser
	integerParser      *integer.IntegerParser
	bulkStringParser   *bulkstring.BulkStringParser
}

type ArrayCollector struct {
	len                 int
	value               []*common.RespValue
	isNull              bool
	isLenParsingStarted bool
}

func (c *ArrayCollector) Collect(value *common.RespValue) {
	c.value = append(c.value, value)
}

func (c *ArrayCollector) Dec() {
	c.len--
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

func (c *ArrayCollector) CollectLenToken(token byte) {
	c.isLenParsingStarted = true
	c.len = (10 * c.len) + int(token-'0')
}

func (c *ArrayCollector) Value() *common.RespValue {
	return common.NewRespValue(
		common.TYPE_ARRAY,
		common.NewRespArray(len(c.value), c.value, c.isNull),
	)
}

func NewArrayParser() *ArrayParser {
	return &ArrayParser{
		state: ARRAY_Q0,
		collector: &ArrayCollector{
			len:                 0,
			value:               make([]*common.RespValue, 0),
			isNull:              false,
			isLenParsingStarted: false,
		},
		simpleStringParser: strings.NewSimpleStringParser(),
		errorParser:        ep.NewSimpleErrorParser(),
		integerParser:      integer.NewIntegerParser(),
		bulkStringParser:   bulkstring.NewBulkStringParser(),
	}
}

func (p *ArrayParser) Reset() {
	p.state = ARRAY_Q0
	p.collector = &ArrayCollector{
		len:                 0,
		value:               make([]*common.RespValue, 0),
		isNull:              false,
		isLenParsingStarted: false,
	}
}

func (p *ArrayParser) Next(token byte, r *bufio.Reader) error {
	switch p.state {
	case ARRAY_Q0:
		switch token {
		case '*':
			p.state = ARRAY_Q1
		default:
			p.state = ARRAY_ERROR
		}
	case ARRAY_Q1:
		switch token {
		case '\r':
			if p.collector.isLenParsingStarted {
				p.state = ARRAY_Q2
			} else {
				p.state = ARRAY_ERROR
			}
		case '*', '\n':
			p.state = ARRAY_ERROR
		case '-':
			p.state = ARRAY_NULL1
		default:
			if !isDigit(token) || isOverflow(token, p.collector.len) {
				p.state = ARRAY_ERROR
			} else {
				p.state = ARRAY_Q1
				p.collector.CollectLenToken(token)
			}
		}
	case ARRAY_Q2:
		switch token {
		case '\n':
			if p.collector.len == 0 {
				p.state = ARRAY_Q5
			} else if p.collector.len > 0 {
				p.state = ARRAY_Q3
			} else {
				p.state = ARRAY_ERROR
			}
		default:
			p.state = ARRAY_ERROR
		}
	case ARRAY_Q3:
		p.state = ARRAY_Q3

		switch token {
		case '+':
			err := r.UnreadByte()
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			value, err := p.simpleStringParser.Parse(r)
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			p.collector.Collect(value)
		case '-':
			err := r.UnreadByte()
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			value, err := p.errorParser.Parse(r)
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			p.collector.Collect(value)
		case ':':
			err := r.UnreadByte()
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			value, err := p.integerParser.Parse(r)
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			p.collector.Collect(value)
		case '$':
			err := r.UnreadByte()
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			value, err := p.bulkStringParser.Parse(r)
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			p.collector.Collect(value)
		case '*':
			arrayParser := NewArrayParser()
			err := r.UnreadByte()
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			value, err := arrayParser.Parse(r)
			if err != nil {
				p.state = ARRAY_ERROR
				return err
			}

			p.collector.Collect(value)
		default:
			p.state = ARRAY_ERROR
			return errors.New("invalid array state")
		}

		p.collector.Dec()
		if p.collector.len == 0 {
			p.state = ARRAY_Q5
		}
	case ARRAY_Q4:
		switch token {
		case '\n':
			p.state = ARRAY_Q5
		default:
			p.state = ARRAY_ERROR
		}
	case ARRAY_Q5:
		p.state = ARRAY_ERROR
	case ARRAY_NULL1:
		switch token {
		case '1':
			p.state = ARRAY_NULL2
			p.collector.isNull = true
		default:
			p.state = ARRAY_ERROR
		}
	case ARRAY_NULL2:
		switch token {
		case '\r':
			p.state = ARRAY_Q4
		default:
			p.state = ARRAY_ERROR
		}
	case ARRAY_ERROR:
		p.state = ARRAY_ERROR
	}

	return nil
}

func (p *ArrayParser) Parse(r *bufio.Reader) (*common.RespValue, error) {
	p.Reset()
	defer p.Reset()

	token, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	err = p.Next(token, r)
	if err != nil {
		return nil, err
	}

	for {
		if p.state == ARRAY_Q5 {
			break
		}

		if p.state == ARRAY_ERROR {
			return nil, errors.New("invalid array")
		}

		token, err := r.ReadByte()
		if err != nil {
			return nil, err
		}

		err = p.Next(token, r)
		if err != nil {
			return nil, err
		}
	}

	return p.collector.Value(), nil
}
