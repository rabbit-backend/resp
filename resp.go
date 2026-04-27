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

	cmd := &Command{
		Args: make([]string, 0),
	}

	command, ok := respArray.Value()[0].Value().(*common.BulkString)
	if !ok {
		return nil, errors.New("failed to parse the command")
	}

	cmd.Command = command.Value()
	for _, arg := range respArray.Value()[1:] {
		arg, ok := arg.Value().(*common.BulkString)
		if !ok {
			return nil, errors.New("failed to parse argument")
		}

		cmd.Args = append(cmd.Args, arg.Value())
	}

	return cmd, nil
}
