package udp

import (
	"context"
	"errors"
	"estacionamiento-backend/internal/app/device"
	apppark "estacionamiento-backend/internal/app/parking"
	device "estacionamiento-backend/internal/domain/device"
	"estacionamiento-backend/internal/domain/events"
	protocol "estacionamiento-backend/internal/domain/protocol"
	"estacionamiento-backend/internal/log"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ServerState int

const (
	Idle ServerState = iota
	Running
)

type Server struct {
	addr   string
	conn   *net.UDPConn
	state  ServerState
	ctx    context.Context
	wg     *sync.WaitGroup
	logger *slog.Logger
	pool   *pgxpool.Pool

	buf               []byte
	connectionManager device.DeviceManager
	statusHandler     *apppark.StatusHandler
	eventBus          events.EventBus
	dispatcher        *protocol.Dispatcher
	healthcheck       *app.HealthChecker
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
	server.connectionManager = app.NewDeviceManager(server, server.dispatcher)
	server.statusHandler = apppark.NewStatusHandler()
	server.healthcheck = app.NewHealthChecker(ctx, wg, server.connectionManager, server.statusHandler)
	server.logger = log.Logger.With("component", "udp-server", "addr", server.addr)
	return server, ctx, cancel
}

func (s *Server) ConfigureDatabase(url string) error {
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return err
	}
	s.pool = pool
	return nil
}

func (s *Server) State() ServerState {
	return s.state
}

func (s *Server) Addr() string {
	return s.addr
}

func (s *Server) Devices() device.DeviceManager {
	return s.connectionManager
}

func (s *Server) Dispatcher() *protocol.Dispatcher {
	return s.dispatcher
}

func (s *Server) StatusHandler() *apppark.StatusHandler {
	return s.statusHandler
}

func (s *Server) SetEventBus(bus events.EventBus) {
	s.eventBus = bus
	s.statusHandler.SetEventBus(bus)
}

func (s *Server) Logger() *slog.Logger {
	return s.logger
}

func (s *Server) Close() {
	s.state = Idle
	s.pool.Close()
	if err := s.conn.Close(); err != nil {
		s.logger.Error("Failed to close UDP connection", "error", err)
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
			s.logger.Error("Failed to close UDP connection", "error", err)
		}
	}()

	s.logger.Info("Listening")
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
		s.logger.Error("Server is not running")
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
				s.logger.Warn("Failed to read from UDP", "error", err)
				continue
			}

			if n == 0 {
				continue
			}
			frame := protocol.Frame(s.buf[:n])
			s.logger.Debug("Received frame", "from", addr.String(), "frame", frame.String())
			if err = frame.Validate(); err != nil {
				s.logger.Warn("Received invalid frame", "from", addr.String(), "frame", frame.String(), "error", err)
				continue
			}
			if err = s.connectionManager.HandlePacket(addr, frame); err != nil {
				s.logger.Warn("Failed to handle packet", "from", addr.String(), "frame", frame.String(), "error", err)
			}
		}
	}
}
