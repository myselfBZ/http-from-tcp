package server

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"

	"github.com/myselfBZ/tcp-http/internal/request"
	"github.com/myselfBZ/tcp-http/internal/response"
)


var (
	ErrServerNotStarted = errors.New("couldn't start the server")
)

type HandlerError struct {
	Message []byte
	StatusCode 	response.StatusCode
}

type Handler func(w *response.Writer , req *request.Request) 

type Server struct {
	mu sync.Mutex

	handler Handler
	port  string
	ln net.Listener
}


func (s *Server) writeError(conn net.Conn, err *HandlerError) {
	response.WriteStatusLine(conn, err.StatusCode)

	defaultHeaders := response.GetDefaultHeaders()

	if err := response.WriteHeaders(conn, defaultHeaders); err != nil  {
		slog.Error("response.WriteHeaders()", "error", err)
		return
	}

	conn.Write(err.Message)
}

func (s *Server) handleConn(conn net.Conn) {

	r, err := request.RequestFromReader(conn)

	if err != nil {
		s.writeError(conn, &HandlerError{
			StatusCode: response.StatusBadRequest,
			Message: []byte(err.Error()),
		})
		return
	}

	fmt.Printf("Request line:\n")
	fmt.Printf(" -Method: %s\n", r.RequestLine.Method)
	fmt.Printf(" -Target: %s\n", r.RequestLine.RequestTarget)
	fmt.Printf(" -Version: %s\n", r.RequestLine.HttpVersion)
	fmt.Printf("Headers:\n")

	for k, v := range r.Headers {
		fmt.Printf(" -%s: %s\n", k, v)
	}

	fmt.Printf("Body:\n")
	fmt.Println("   ", string(r.Body))

	res := response.NewWriter(conn)

	s.handler(res, r)
}


func (s *Server) listen() {
	for {
		conn, err := s.ln.Accept()

		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return 
			}

			fmt.Println("Couldn't accept connection", err)
			continue
		}

		go s.handleConn(conn)
	}
}

func Serve(port int, handlFunc Handler) (*Server, error) {
	portStr := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", portStr)
	if err != nil {
		return nil, errors.Join(ErrServerNotStarted, err)
	}

	s := &Server{
		ln: ln,
		mu: sync.Mutex{},
		port: portStr, 
		handler: handlFunc,
	}

	go s.listen()

	return s, nil
}

func (s *Server) Close() error {
	s.mu.Lock()
	err := s.ln.Close()
	s.mu.Unlock()
	return err
}
