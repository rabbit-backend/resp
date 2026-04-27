package bulkstring

import (
	"bufio"
	"errors"
	"math"

	"github.com/rabbit-backend/resp/common"
)

type bulkStringParserState byte

const (
	BULK_STRING_Q0 bulkStringParserState = 0
	BULK_STRING_Q1 bulkStringParserState = 1
	BULK_STRING_Q2 bulkStringParserState = 2
	BULK_STRING_Q3 bulkStringParserState = 3
	BULK_STRING_Q4 bulkStringParserState = 4
	BULK_STRING_Q5 bulkStringParserState = 5
	BULK_STRING_Q6 bulkStringParserState = 6

	BULK_STRING_NULL_Q0 bulkStringParserState = 7
	BULK_STRING_NULL_Q1 bulkStringParserState = 8
	BULK_STRING_NULL_Q2 bulkStringParserState = 9
)

type BulkStringParser struct {
	state     bulkStringParserState
	collector *BulkStringCollector
}

type BulkStringCollector struct {
	len    int
	value  []byte
	isNull bool
}

func (c *BulkStringCollector) CollectValueToken(token byte) {
	c.value = append(c.value, token)
}

func (c *BulkStringCollector) CollectLenToken(token byte) {
	c.len = (10 * c.len) + int(token-'0')
}

func (c *BulkStringCollector) Dec() {
	c.len--
}

func (c *BulkStringCollector) Value() *common.RespValue {
	return common.NewRespValue(
		common.TYPE_BULK_STRING,
		common.NewBulkString(len(string(c.value)), string(c.value), c.isNull),
	)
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

func NewBulkStringParser() *BulkStringParser {
	return &BulkStringParser{
		state: BULK_STRING_Q0,
		collector: &BulkStringCollector{
			len:    0,
			value:  make([]byte, 0),
			isNull: false,
		},
	}
}

func (p *BulkStringParser) Reset() {
	p.state = BULK_STRING_Q0
	p.collector = &BulkStringCollector{
		len:    0,
		value:  make([]byte, 0),
		isNull: false,
	}
}

func (p *BulkStringParser) Next(token byte) {
	switch p.state {
	case BULK_STRING_Q0:
		switch token {
		case '$':
			p.state = BULK_STRING_Q1
		default:
			p.state = BULK_STRING_Q6
		}
	case BULK_STRING_Q1:
		switch token {
		case '\r':
			p.state = BULK_STRING_Q2
		case '$', '\n':
			p.state = BULK_STRING_Q6
		case '-':
			p.state = BULK_STRING_NULL_Q0
		default:
			if !isDigit(token) || isOverflow(token, p.collector.len) {
				p.state = BULK_STRING_Q6
			} else {
				p.state = BULK_STRING_Q1
				p.collector.CollectLenToken(token)
			}
		}
	case BULK_STRING_Q2:
		switch token {
		case '\n':
			p.state = BULK_STRING_Q3
		default:
			p.state = BULK_STRING_Q6
		}
	case BULK_STRING_Q3:
		if p.collector.len == 0 && token == '\r' {
			p.state = BULK_STRING_Q4
		} else if p.collector.len > 0 {
			p.state = BULK_STRING_Q3
			p.collector.CollectValueToken(token)
			p.collector.Dec()
		} else {
			p.state = BULK_STRING_Q6
		}
	case BULK_STRING_Q4:
		switch token {
		case '\n':
			p.state = BULK_STRING_Q5
		default:
			p.state = BULK_STRING_Q6
		}
	case BULK_STRING_Q5:
		p.state = BULK_STRING_Q6
	case BULK_STRING_Q6:
		p.state = BULK_STRING_Q6
	case BULK_STRING_NULL_Q0:
		switch token {
		case '1':
			p.state = BULK_STRING_NULL_Q1
			p.collector.isNull = true
		default:
			p.state = BULK_STRING_Q6
		}
	case BULK_STRING_NULL_Q1:
		switch token {
		case '\r':
			p.state = BULK_STRING_NULL_Q2
		default:
			p.state = BULK_STRING_Q6
		}
	case BULK_STRING_NULL_Q2:
		switch token {
		case '\n':
			p.state = BULK_STRING_Q5
		default:
			p.state = BULK_STRING_Q6
		}
	}
}

func (p *BulkStringParser) Parse(r *bufio.Reader) (*common.RespValue, error) {
	p.Reset()
	defer p.Reset()

	token, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	p.Next(token)
	for {
		if p.state == BULK_STRING_Q5 {
			break
		}

		if p.state == BULK_STRING_Q6 {
			return nil, errors.New("invalid bulk string")
		}

		token, err := r.ReadByte()
		if err != nil {
			return nil, err
		}

		p.Next(token)
	}

	return p.collector.Value(), nil
}
