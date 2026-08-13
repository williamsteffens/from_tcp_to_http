package server

import (
	"fmt"
	"io"
	"net"

	"boot.williamsavvas.tv/internal/request"
	"boot.williamsavvas.tv/internal/response"
)

type Handler func(w *response.Writer, req *request.Request)

type Server struct {
	port uint16
	handler Handler
	closed bool
}

func runConnection(s *Server, conn io.ReadWriteCloser) {
	defer conn.Close()

	responseWriter := response.NewWriter(conn)
	r, err := request.RequestFromReader(conn) 
	if err != nil {
		responseWriter.WriteStatusLine(response.StatusBadRequest)
		responseWriter.WriteHeaders(response.GetDefaultHeaders(0))
		return
	}

	s.handler(responseWriter, r)
}

func runServer(s *Server, listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		if s.closed {
			conn.Close()
			return
		}
		// multiplex the connection to a goroutine
		// means that the connection will be handled in a separate thread of execution
		// this allows the server to handle multiple connections concurrently
		go runConnection(s, conn)
	}
}

func Serve(port uint16, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		port: port,
		closed: false,
		handler: handler,
	}

	go runServer(server, listener)

	return server, nil
}

func (s *Server) Close() error {
	s.closed = true
	return nil
}