package gohm

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Server struct {
	cancel  context.CancelFunc
	ctx     context.Context
	monitor *Monitor
	server  *http.Server
}

var upgrader = websocket.Upgrader{}

func (s *Server) watchMonitor() {
	for {
		updateChannel := s.monitor.UpdateChannel()

		select {
		case <-s.ctx.Done():
			return
		case statistics := <-updateChannel:
			log.Println(statistics)
		}
	}
}

func webSocketHandler(responseWriter http.ResponseWriter, request *http.Request) {
	connection, connectionErr := upgrader.Upgrade(responseWriter, request, nil)
	if connectionErr != nil {
		log.Println(connectionErr)

		return
	}

	defer connection.Close()

	//TODO: Do
}

func NewServer(monitor *Monitor, port int) (*Server, error) {
	return &Server{
		monitor: monitor,
		server:  &http.Server{Addr: fmt.Sprintf(":%d", port)},
	}, nil
}

func (s *Server) Start(ctx context.Context, onExit func(error)) {
	if s.ctx != nil {
		return
	}

	s.ctx, s.cancel = context.WithCancel(context.Background())

	http.HandleFunc("/ws", webSocketHandler)

	go func() {
		defer s.cancel()

		listenErr := s.server.ListenAndServe()

		onExit(listenErr)
	}()

	go s.watchMonitor()
}

func (s *Server) Stop() error {
	if s.ctx == nil {
		return nil
	}

	return s.server.Shutdown(s.ctx)
}
