package resp

import (
	"bufio"

	"github.com/rabbit-backend/resp/arrays"
	"github.com/rabbit-backend/resp/common"
)

type CommandParser struct {
	r           *bufio.Reader
	arrayParser arrays.ArrayParser
}

func NewCommandParser(r *bufio.Reader) *CommandParser {
	return &CommandParser{
		r:           r,
		arrayParser: *arrays.NewArrayParser(),
	}
}

func (p *CommandParser) ParseCommand() (*common.RespValue, error) {
	return p.arrayParser.Parse(p.r)
}
