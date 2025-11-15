package request

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {

	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}

	readEndIdx := cr.pos + cr.numBytesPerRead
	readEndIdx = min(readEndIdx, len(cr.data))
	n = copy(p, cr.data[cr.pos:readEndIdx])
	cr.pos += n

	return n, nil
}


func TestRequestLineParse(t *testing.T) {

	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}
	// Test: Good GET Request line
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	require.Equal(t, "GET", r.RequestLine.Method)
	require.Equal(t, "/", r.RequestLine.RequestTarget)
	require.Equal(t, "1.1", r.RequestLine.HttpVersion)

	reader = &chunkReader{
		data:            "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}
	// Test: Good GET Request line with path
	r, err = RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	require.Equal(t, "GET", r.RequestLine.Method)
	require.Equal(t, "/coffee", r.RequestLine.RequestTarget)
	require.Equal(t, "1.1", r.RequestLine.HttpVersion)
	require.Equal(t, "localhost:42069", r.Headers.Get("host"))
	// Test: Invalid number of parts in request line
	reader = &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost : localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}
	_, err = RequestFromReader(reader)
	require.Error(t, err)


	reader = &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost : localhost:42069\r\n\r\n",
		numBytesPerRead: 3,
	}
	r, err = RequestFromReader(reader)
	require.Error(t, err)

}

func TestRequestBodyParse(t *testing.T) {

	// Test: Standard Body
	reader := &chunkReader{
		data: "POST /submit HTTP/1.1\r\n" +
		"Host: localhost:42069\r\n" +
		"Content-Length: 13\r\n" +
		"\r\n" +
		"hello world!\n",
		numBytesPerRead: 3,
	}

	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	require.Equal(t, "hello world!\n", string(r.Body))

	// Test: Body shorter than reported content length
	reader = &chunkReader{
		data: "POST /submit HTTP/1.1\r\n" +
		"Host: localhost:42069\r\n" +
		"Content-Length: 20\r\n" +
		"\r\n" +
		"partial content",
		numBytesPerRead: 3,
	}
	r, err = RequestFromReader(reader)
	require.Error(t, err)

	// Test: Body longer than reported on "Content-Length" header
	reader = &chunkReader{
		data: "POST /submit HTTP/1.1\r\n" +
		"Host: localhost:42069\r\n" +
		"Content-Length: 9\r\n" +
		"\r\n" +
		"hello world!\n",
		numBytesPerRead: 3,
	}

	r, err = RequestFromReader(reader)
	require.Equal(t, ERROR_CONTENT_LENGTH_EXCEEDED, err)

	// Test: No Content-Length but Body Exists
	reader = &chunkReader{
		data: "POST /submit HTTP/1.1\r\n" +
		"Host: localhost:42069\r\n" +
		"\r\n" +
		"hello world!\n",
		numBytesPerRead: 3,
	}


	r, err = RequestFromReader(reader)
	require.Equal(t, ERROR_CONTENT_LENGTH_EXCEEDED, err)
}

