// Package atqueue provides the AT command queue server
// Uses Unix socket in /tmp for communication
package atqueue

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	SocketPath = "/tmp/cyberd.sock"
	StatePath  = "/tmp/cyberd.state"
)

// Server manages the AT command queue
type Server struct {
	queue   *Queue
	serial  *SerialPort
	socket  net.Listener
	clients map[net.Conn]bool
	mu      sync.RWMutex
	running bool
}

// NewServer creates a new AT queue server
func NewServer(primaryDev, secondaryDev string, baud int) (*Server, error) {
	// Open serial port
	port, err := OpenSerial(primaryDev, baud)
	if err != nil {
		return nil, fmt.Errorf("open serial: %w", err)
	}

	// Remove old socket
	os.Remove(SocketPath)

	// Create Unix socket
	sock, err := net.Listen("unix", SocketPath)
	if err != nil {
		port.Close()
		return nil, fmt.Errorf("listen socket: %w", err)
	}

	// Make socket accessible
	os.Chmod(SocketPath, 0666)

	return &Server{
		queue:   NewQueue(),
		serial:  port,
		socket:  sock,
		clients: make(map[net.Conn]bool),
		running: true,
	}, nil
}

// Start starts the server
func (s *Server) Start() {
	// Start dispatcher
	go s.dispatcher()

	// Start response reader
	go s.responseReader()

	// Accept connections
	for s.running {
		conn, err := s.socket.Accept()
		if err != nil {
			if s.running {
				fmt.Fprintf(os.Stderr, "Accept error: %v\n", err)
			}
			continue
		}

		s.mu.Lock()
		s.clients[conn] = true
		s.mu.Unlock()

		go s.handleClient(conn)
	}
}

// Stop stops the server
func (s *Server) Stop() {
	s.running = false
	s.socket.Close()
	s.serial.Close()
}

// handleClient handles a client connection
func (s *Server) handleClient(conn net.Conn) {
	defer func() {
		conn.Close()
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
	}()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		// Parse command: "AT+CSQ" or "AT+CSQ:timeout" or "URGENT:AT+CFUN=1,1"
		cmd, prio, timeout := parseCommand(line)

		// Create request
		req := &Request{
			ID:      NextID(),
			Command: cmd,
			Prio:    prio,
			Timeout: timeout,
			RespCh:  make(chan *Response, 1),
		}

		// Enqueue
		if !s.queue.Enqueue(req) {
			fmt.Fprintf(conn, "ERROR: queue full\n")
			continue
		}

		// Wait for response
		select {
		case resp := <-req.RespCh:
			if resp.Error != "" {
				fmt.Fprintf(conn, "ERROR: %s\n", resp.Error)
			} else {
				fmt.Fprintf(conn, "OK: %s\n", resp.Data)
			}
		case <-time.After(time.Duration(timeout) * time.Millisecond):
			fmt.Fprintf(conn, "ERROR: timeout\n")
		}
	}
}

// dispatcher dispatches commands from queue to serial
func (s *Server) dispatcher() {
	for s.running {
		req := s.queue.DequeuePriority()
		if req == nil {
			time.Sleep(1 * time.Millisecond)
			continue
		}

		// Send to serial
		s.serial.Drain()
		cmd := req.Command + "\r"
		_, err := s.serial.Write([]byte(cmd))
		if err != nil {
			req.RespCh <- &Response{Error: err.Error()}
			continue
		}

		// Wait for response - use ReadResponse which handles the full transaction
		resp := s.serial.ReadResponse(req.Timeout)
		req.RespCh <- resp

		// Update state if applicable
		s.updateState(req.Command, resp)
	}
}

// responseReader monitors for unsolicited responses (URCs)
// Note: Command responses are handled synchronously by dispatcher
func (s *Server) responseReader() {
	// This goroutine monitors for URCs when no command is pending
	// For now, we skip this to avoid conflicts with dispatcher's synchronous reads
	// Future: implement proper URC handling with a read buffer
}

// handleUnsolicited handles URCs (SMS, etc)
func (s *Server) handleUnsolicited(data []byte) {
	// Parse for +CMTI, +QIURC, etc
	str := string(data)
	if strings.Contains(str, "+CMTI:") {
		// New SMS indication
		// TODO: Notify SMS handler
	}
}

// updateState updates shared state file
func (s *Server) updateState(cmd string, resp *Response) {
	// Parse common responses and update state file
	state := make(map[string]string)

	if strings.Contains(cmd, "+CSQ") && resp.Error == "" {
		// Parse +CSQ: 25,99
		state["csq"] = extractValue(resp.Data, "+CSQ:")
	}

	if strings.Contains(cmd, "+QTEMP") && resp.Error == "" {
		state["temp"] = extractValue(resp.Data, "+QTEMP:")
	}

	// Write state to file
	if len(state) > 0 {
		writeState(state)
	}
}

// parseCommand parses command string
func parseCommand(line string) (cmd string, prio Priority, timeout int) {
	prio = PrioNormal
	timeout = 5000 // 5s default

	// Check for priority prefix
	if strings.HasPrefix(line, "URGENT:") {
		prio = PrioUrgent
		line = line[7:]
	} else if strings.HasPrefix(line, "HIGH:") {
		prio = PrioHigh
		line = line[5:]
	} else if strings.HasPrefix(line, "BG:") {
		prio = PrioBackground
		line = line[3:]
	}

	// Check for timeout suffix
	if idx := strings.LastIndex(line, ":"); idx > 0 {
		if t, err := strconv.Atoi(line[idx+1:]); err == nil {
			timeout = t
			line = line[:idx]
		}
	}

	return line, prio, timeout
}

// extractValue extracts value from AT response
func extractValue(data, prefix string) string {
	lines := strings.Split(data, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(line[len(prefix):])
		}
	}
	return ""
}

// writeState writes state to tmp file
func writeState(state map[string]string) {
	f, err := os.OpenFile(StatePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	for k, v := range state {
		fmt.Fprintf(f, "%s=%s\n", k, v)
	}
}

// SendCommand sends command via socket (client-side)
func SendCommand(cmd string) (string, error) {
	conn, err := net.Dial("unix", SocketPath)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	fmt.Fprintf(conn, "%s\n", cmd)

	resp, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(resp), nil
}
