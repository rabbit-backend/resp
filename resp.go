package resp

import (
	"bufio"
	"errors"

	"github.com/rabbit-backend/resp/arrays"
	"github.com/rabbit-backend/resp/common"
)

type CommandParser struct {
	r           *bufio.Reader
	arrayParser arrays.ArrayParser
}

type Command struct {
	Command string
	Args    []string
}

func NewCommandParser(r *bufio.Reader) *CommandParser {
	return &CommandParser{
		r:           r,
		arrayParser: *arrays.NewArrayParser(),
	}
}

func (p *CommandParser) ParseCommand() (*Command, error) {
	resp, err := p.arrayParser.Parse(p.r)
	if err != nil {
		return nil, err
	}

	respArray, ok := resp.Value().(*common.RespArray)
	if !ok {
		return nil, errors.New("invalid resp array")
	}

	if respArray.IsNull() || respArray.Len() == 0 {
		return nil, errors.New("invalid command")
	}

	cmd := &Command{}
	cmd.Command, ok = respArray.Value()[0].Value().(string)
	if !ok {
		return nil, errors.New("failed to parse command")
	}

	args := make([]string, respArray.Len()-1)
	for i, val := range respArray.Value()[1:] {
		argument, ok := val.Value().(string)
		if !ok {
			return nil, errors.New("failed to parse argument")
		}

		args[i] = argument
	}

	cmd.Args = args
	return cmd, nil
}
