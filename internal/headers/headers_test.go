package headers

import (
	"testing"

	"github.com/stretchr/testify/require"
)


func TestHeadersParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	require.Equal(t, "localhost:42069", headers.Get("Host"))
	require.Equal(t, 25, n)
	require.True(t, done)

	// Test: Valid multiple headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nContent-Type: application/json\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	require.Equal(t, "localhost:42069", headers.Get("Host"))
	require.Equal(t, 57, n)
	require.True(t, done)

	// Test: Invalid Char
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nCßntent-Type: application/json\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	require.False(t, done)
	require.Equal(t, n, 0)

	// Test: multiple Values
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nHost: localhost:3000\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.True(t, done)
	require.Equal(t, "localhost:42069,localhost:3000", headers.Get("Host"))
	require.Equal(t, n, 47)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	require.Equal(t, 0, n)
	require.False(t, done)
}
