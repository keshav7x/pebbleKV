package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	maxBulkArr = 512 * 1024 * 1024
	maxArrLen  = 1_000_000
	maxDepth   = 128
)

type Parser struct {
	reader *bufio.Reader //Reading 1 byte at a time directly from net socket makes a slow OS system bufio.Reader grabs chunks (default 4kb) in memory so ReadString() and ReadByte() are fast
}

func NewParser(r io.Reader) *Parser {
	return &Parser{
		reader: bufio.NewReader(r),
	}
}

func (p *Parser) ReadLine() (string, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(line, "\r\n") {
		return "", fmt.Errorf("invalid RESP line ending")
	}
	string := strings.TrimSuffix(line, "\r\n")
	return string, nil
}

func (p *Parser) ParseBulkString() (Value, error) {
	line, err := p.ReadLine()
	if err != nil {
		return Value{}, err
	}
	length, err := strconv.ParseInt(line, 10, 64)
	if err != nil {
		return Value{}, fmt.Errorf("invalid bulk string length: %w", err)
	}

	if length == -1 {
		return Value{
			Kind: byte(BulkString),
			Null: true,
		}, nil
	}

	if length < 0 || length > maxArrLen {
		return Value{}, fmt.Errorf("invalid bulk string length: %d", length)
	}
	data := make([]byte, int(length)+2)

	//io.ReadFull() tumhare reader se bytes read karke data slice mein fill karega
	_, err = io.ReadFull(p.reader, data)
	if err != nil {
		return Value{}, err
	}
	if data[len(data)-2] != '\r' || data[len(data)-1] != '\n' {
		return Value{}, fmt.Errorf("invalid bulk string terminator")
	}
	return Value{
		Kind: byte(BulkString),
		Str:  string(data[:length]),
	}, nil

}

func (p *Parser) parseInt() (Value, error) {
	line, err := p.ReadLine()
	if err != nil {
		return Value{}, err
	}
}
