package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"

	"boot.williamsavvas.tv/internal/headers"
)

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

type parserState string
const (
	StateInit    parserState = "init"
	StateDone    parserState = "done"
	StateHeaders parserState = "headers"
	StateBody    parserState = "body"
	StateError   parserState = "error"
)

type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	Body        []byte

	state       parserState
}

func getInt(headers *headers.Headers, name string, defaultValue int) int {
	val, ok := headers.Get(name)
	if !ok {
		return defaultValue
	}

	value, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}

	return value
}

func newRequest() *Request {
	return &Request{
		state:   StateInit,
		Headers: headers.NewHeaders(),
		Body:    []byte{},
	}
}

func (r *Request) hasBody() bool {
	length := getInt(r.Headers, "content-length", -1)
	return length > 0
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

dance:
	for {
		currentData := data[read:]

		switch r.state {
		case StateError:
			return 0, ErrorRequestInErrorState

		case StateInit:
			rl, n, err := parseRequestLine(currentData)
			if err != nil {
				r.state = StateError
				return 0, err
			}

			// if n is 0, then we have not read enough data to parse the request line
			if 0 == n {
				break dance
			}

			r.RequestLine = *rl
			read += n

			r.state = StateHeaders

		case StateHeaders:
			n, done, err := r.Headers.Parse(currentData)
			if err != nil {
				r.state = StateError
				return 0, err
			}

			if 0 == n {
				break dance
			}

			read += n

			if done {
				r.state = StateBody
			}

		case StateBody:
			if !r.hasBody() {
				r.state = StateDone
				break dance
			}

			if len(currentData) == 0 {
				break dance
			}

			length := getInt(r.Headers, "content-length", 0)
			if len(r.Body) >= length {
				r.state = StateDone
				break dance
			}

			remaining := min(length - len(r.Body), len(currentData))
			if remaining > 0 {
				r.Body = append(r.Body, currentData[:remaining]...)
				read += remaining
			}

			if len(r.Body) >= length {
				r.state = StateDone
			}

		case StateDone:
			break dance

		default:
			panic("somehow we have broken the statemachine, gulp")
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == StateDone || r.state == StateError
}

var ErrorMalformedRequestLine = fmt.Errorf("malformed request-line")
var ErrorUnsupportedHttpVersion = fmt.Errorf("unsupported HTTP version")
var ErrorRequestInErrorState = fmt.Errorf("request is in error state")
var SEPARATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	// when using string:
	// could also do before, after, ok := strings.Cut(b, SEPARATOR)
	// and then check if ok is false, and set startline := before, restOfMsg := after
	idx := bytes.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	}

	startLine := b[:idx]
	read := idx + len(SEPARATOR)

	parts := bytes.Split(startLine, []byte(" "))
	// we dont have method, path, and http protocol version
	if len(parts) != 3 {
		return nil, 0, ErrorMalformedRequestLine
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 ||
		!bytes.Equal(httpParts[0], []byte("HTTP")) ||
		!bytes.Equal(httpParts[1], []byte("1.1")) {
		return nil, 0, ErrorUnsupportedHttpVersion
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1]),
	}

	return rl, read, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	// NOTE: the buffer could get overflowed if the request is too large, but we will ignore that for now
	buf := make([]byte, 1024)
	bufLen := 0

	for !request.done() {
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("unable to read from reader"),
				err,
			)
		}

		if n > 0 {
			bufLen += n
			readN, err := request.parse(buf[:bufLen])
			if err != nil {
				return nil, err
			}

			copy(buf, buf[readN:bufLen])
			bufLen -= readN
		}

		if err == io.EOF && !request.done() {
			return nil, fmt.Errorf("unexpected EOF while parsing request")
		}
	}

	return request, nil
}
