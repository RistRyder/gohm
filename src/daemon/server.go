package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Server struct {
	cancel  context.CancelFunc
	clients map[string]*websocket.Conn
	ctx     context.Context
	monitor *Monitor
	server  *http.Server
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (s *Server) watchMonitor() {
	for {
		updateChannel := s.monitor.UpdateChannel()

		select {
		case <-s.ctx.Done():
			return
		case statistics := <-updateChannel:
			go func() {
				statisticsBytes, marshalErr := json.Marshal(statistics)
				if marshalErr != nil {
					log.Println(marshalErr)

					return
				}

				for _, client := range s.clients {
					go func() {
						writeErr := client.WriteMessage(websocket.TextMessage, statisticsBytes)
						if writeErr != nil {
							log.Println(writeErr)
						}
					}()
				}
			}()
		}
	}
}

func (s *Server) webSocketHandler(responseWriter http.ResponseWriter, request *http.Request) {
	connection, connectionErr := upgrader.Upgrade(responseWriter, request, nil)
	if connectionErr != nil {
		log.Println(connectionErr)

		return
	}

	remoteAddress := connection.RemoteAddr().String()

	log.Printf("client %s connected\n", remoteAddress)

	s.clients[remoteAddress] = connection

	go func() {
		for {
			if _, _, readErr := connection.NextReader(); readErr != nil {
				defer connection.Close()

				delete(s.clients, remoteAddress)

				log.Printf("client %s disconnected\n", remoteAddress)

				break
			}
		}
	}()
}

func NewServer(monitor *Monitor, port int) (*Server, error) {
	return &Server{
		clients: make(map[string]*websocket.Conn),
		monitor: monitor,
		server:  &http.Server{Addr: fmt.Sprintf(":%d", port)},
	}, nil
}

func (s *Server) Start(ctx context.Context, onExit func(error)) {
	if s.ctx != nil {
		return
	}

	s.ctx, s.cancel = context.WithCancel(context.Background())

	http.HandleFunc("/ws", s.webSocketHandler)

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
