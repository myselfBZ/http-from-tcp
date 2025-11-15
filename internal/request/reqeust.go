package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/myselfBZ/tcp-http/internal/headers"
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	state       parserState
	Body        []byte
}

func (r *Request) done() bool {
	return r.state == StateDone
}

func (r *Request) getIntOffHeaders(key string,  def int) int {
	contentLenght := r.Headers.Get(key)

	if contentLenght == "" {
		return def
	}

	length, err := strconv.Atoi(contentLenght)
	if err != nil {
		return def
	}
	return length
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

	for {
		switch r.state {
		case StateInit:
			rl, n, err := parseRequestLine(data)

			if err != nil {
				return 0, err
			}

			if n == 0 {
				return 0, nil
			}

			r.RequestLine = *rl
			read += n

			r.state = StateParseHeaders

		case StateParseHeaders:
			n, done, err := r.Headers.Parse(data[read:])
			if err != nil {
				return 0, err
			}

			if n == 0 {
				return read, nil
			}


			read += n

			if done {
				r.state = StateParseBody
			}

		case StateParseBody:
			contentLenght := r.getIntOffHeaders("content-length", 0)

			if contentLenght == 0 {

				if len(data[read:]) > 0 {
					return 0, ERROR_CONTENT_LENGTH_EXCEEDED
				}
				r.state = StateDone
				break
			}

			if len(data[read:]) == 0 {
				return read, nil
			}

			r.Body = append(r.Body, data[read:]...)
			read += len(data[read:])

			remaining := contentLenght - len(r.Body)

			if remaining < 0 {
				return 0, ERROR_CONTENT_LENGTH_EXCEEDED
			}
			if len(r.Body) >= contentLenght {
				r.state = StateDone
			}
		case StateDone:
			return read, nil
		}
	}
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func (r *RequestLine) ValidHTTP() bool {
	return r.HttpVersion == "1.1"
}


var (
	ERROR_BAD_RL = fmt.Errorf("malformed request-line")
	ERROR_UNSUPPORTED_HTTP = fmt.Errorf("unsupported http version")
	ERROR_CONTENT_LENGTH_EXCEEDED = fmt.Errorf("content length exceeded")
)


var SEP = []byte("\r\n")

type parserState string

const (
	StateInit         parserState = "init"
	StateDone         parserState = "done"
	StateParseHeaders parserState = "parseHeaders"
	StateParseBody    parserState = "parseBody"
)

func parseRequestLine(requestStr []byte) (*RequestLine, int, error) {
	idx := bytes.Index(requestStr, SEP)

	if idx < 0 {
		return nil, 0, nil
	}

	startLine := requestStr[:idx]
	read := idx + len(SEP)

	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return nil, read, ERROR_BAD_RL
	}

	versionParts := bytes.Split(parts[2], []byte("/"))

	if len(versionParts) != 2 || !bytes.Equal(versionParts[0], []byte("HTTP")) {
		return nil, read, ERROR_BAD_RL
	}

	rl := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(versionParts[1]),
	}

	if !rl.ValidHTTP() {
		return nil, read, ERROR_UNSUPPORTED_HTTP
	}

	return rl, read, nil

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{
		state:   StateInit,
		Headers: headers.NewHeaders(),
	}

	buff := make([]byte, 1024)
	buffLen := 0

	for !request.done() {
		n, err := reader.Read(buff[buffLen:])

		if err != nil {

			if err == io.EOF {
				break
			}

			return nil, err
		}

		buffLen += n

		readN, err := request.parse(buff[:buffLen])

		if err != nil {
			return nil, err
		}

		copy(buff, buff[readN:buffLen])
		buffLen -= readN
	}

	contentLenght := request.getIntOffHeaders("content-length", 0)

	if contentLenght != len(request.Body) {
		return nil, errors.New("content lenght didn't match")
	}

	return request, nil
}
