package server

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
)

type Server struct {
	listener net.Listener
	handler  Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	s := &Server{listener: listener, handler: handler}
	go func() {
		s.listen()
	}()
	return s, nil
}

func (s *Server) Close() error {
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			// fmt.Println(err.Error())
			continue
		}
		go func() {
			s.handle(conn)
		}()
	}
}

func (s *Server) handle(conn net.Conn) {
	req, err := request.RequestFromReader(conn)
	defer conn.Close()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	s.handler(conn, req)
}
