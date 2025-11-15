package response

import (
	"errors"
	"fmt"
	"io"
	"maps"

	"github.com/myselfBZ/tcp-http/internal/headers"
)

type StatusCode int

var (
	ErrInvalidStatusCode = errors.New("invalid status code")
)

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

var reasonPhrases = map[StatusCode]string{
	StatusOK:                  "HTTP/1.1 200 OK",
	StatusBadRequest:          "HTTP/1.1 400 Bad Request",
	StatusInternalServerError: "HTTP/1.1 500 Internal Server Error",
}

type writerState string

const (
	WriterInit    writerState = "init"
	WriterHeaders writerState = "headers"
	WriterBody    writerState = "body"
)

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		state: WriterInit,
		writer: writer,
	}
}

type Writer struct {
	writer        io.Writer
	state         writerState
	contentLength int
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != WriterInit {
		return errors.New("superflous")
	}

	defer func() {
		w.state = WriterHeaders
	}()

	phrase, ok := reasonPhrases[statusCode]
	if !ok {
		return ErrInvalidStatusCode
	}
	phrase += "\r\n"
	_, err := w.writer.Write([]byte(phrase))
	return err
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != WriterHeaders {
		return fmt.Errorf("wrong order write to headers: %s\n", w.state)
	}

	defaultHeaders := GetDefaultHeaders()

	maps.Copy(headers, defaultHeaders)

	defer func() {
		w.state = WriterBody
	}()

	headersText := ""

	for k, v := range headers {
		headersText += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	headersText += "\r\n"

	_, err := w.writer.Write([]byte(headersText))
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	if err != nil {
		return 0, err
	}

	w.contentLength += n
	return n, err
}

func (s *Writer) ContentLength() int {
	return s.contentLength
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	headersText := ""

	for k, v := range headers {
		headersText += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	headersText += "\r\n"

	_, err := w.Write([]byte(headersText))
	return err
}

func GetDefaultHeaders() headers.Headers {
	h := headers.Headers{
		"Connection":     "close",
	}

	return h
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	phrase, ok := reasonPhrases[statusCode]
	if !ok {
		return ErrInvalidStatusCode
	}
	phrase += "\r\n"
	_, err := w.Write([]byte(phrase))
	return err
}
