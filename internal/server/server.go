package server

import (
	"fmt"
	"net"
)

type Server struct {
	listener net.Listener
}

func Serve(port int) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	s := &Server{listener: listener}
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
			fmt.Println(err.Error())
			continue
		}
		go func() {
			s.handle(conn)
		}()
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	resp := `HTTP/1.1 200 OK
Content-Type: text/plain
Content-Length: 13

Hello World!`
	conn.Write([]byte(resp))
}
