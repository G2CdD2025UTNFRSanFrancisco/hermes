package network

import (
	"context"
	"errors"
	"estacionamiento-backend/internal"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/parking"
	"estacionamiento-backend/internal/protocol"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net"
	"sync"
	"time"
)

type ServerState int

const (
	Idle ServerState = iota
	Running
)

type Server struct {
	addr  string
	conn  *net.UDPConn
	state ServerState
	ctx   context.Context
	wg    *sync.WaitGroup
	pool  *pgxpool.Pool

	buf               []byte
	connectionManager device.Manager
	statusHandler     *parking.StatusHandler
	dispatcher        *protocol.Dispatcher
	healthcheck       *internal.HealthChecker
}

func NewServer(addr string, ctx context.Context, wg *sync.WaitGroup) (*Server, context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	server := &Server{
		addr:  addr,
		state: Idle,
		ctx:   ctx,
		wg:    wg,
		buf:   make([]byte, protocol.MaxFrameSize),
	}
	server.dispatcher = protocol.NewDispatcher()
	server.connectionManager = device.NewDeviceManager(server, server.dispatcher)
	server.statusHandler = parking.NewStatusHandler()
	server.healthcheck = internal.NewHealthChecker(ctx, wg, server.connectionManager, server.statusHandler)
	return server, ctx, cancel
}

func (s *Server) ConfigureDatabase(url string) {
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal(err)
	}
	s.pool = pool
}

func (s *Server) State() ServerState {
	return s.state
}

func (s *Server) Addr() string {
	return s.addr
}

func (s *Server) Devices() device.Manager {
	return s.connectionManager
}

func (s *Server) Dispatcher() *protocol.Dispatcher {
	return s.dispatcher
}

func (s *Server) StatusHandler() *parking.StatusHandler {
	return s.statusHandler
}

func (s *Server) Close() {
	s.state = Idle
	s.pool.Close()
	if err := s.conn.Close(); err != nil {
		log.Fatalln("Failed to close UDP connection:", err)
	}
}

func (s *Server) Start() error {
	addr, err := net.ResolveUDPAddr("udp", s.addr)
	if err != nil {
		return err
	}
	s.conn, err = net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	s.state = Running

	go func() {
		<-s.ctx.Done()
		if err := s.conn.Close(); err != nil {
			log.Fatalln("Failed to close UDP connection:", err)
		}
	}()

	log.Printf("Listening on %s", s.addr)
	go s.healthcheck.Start()
	return nil
}

func (s *Server) Send(addr *net.UDPAddr, frame protocol.Frame) error {
	if _, err := s.conn.WriteToUDP(frame, addr); err != nil {
		return err
	}
	return nil
}

func (s *Server) Pool() *pgxpool.Pool {
	return s.pool
}

func (s *Server) Listen() {
	if s.state != Running {
		log.Fatalln("You can only listen on running server")
		return
	}
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			err := s.conn.SetReadDeadline(time.Now().Add(time.Second))
			if err != nil {
				continue
			}
			n, addr, err := s.conn.ReadFromUDP(s.buf)
			if err != nil {
				var netErr net.Error
				if errors.As(err, &netErr) && netErr.Timeout() {
					continue
				}
				log.Println("Failed to read from socket:", err)
				continue
			}

			if n == 0 {
				continue
			}
			frame := protocol.Frame(s.buf[:n])
			if err = frame.Validate(); err != nil {
				log.Printf("Received from %s invalid frame: %s\n", addr.String(), err)
				continue
			}
			if err = s.connectionManager.HandlePacket(addr, frame); err != nil {
				log.Printf("Failed to handle packet from %s frame: %s\n", addr.String(), err)
			}
		}
	}
}
