// Package atqueue provides serial port access
package atqueue

import (
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Linux-specific constants for cross-compilation from macOS to Linux ARM
const (
	// Baud rate mask
	CBAUD = 0o010017
	// File control commands
	F_GETFL = 3
	F_SETFL = 4
	// Terminal control - Linux specific ioctls
	TCGETS = 0x5401
	TCSETS = 0x5402
)

// SerialPort is a serial port with thread-safe access
type SerialPort struct {
	fd   int
	open bool
	mu   sync.Mutex
}

// OpenSerial opens a serial port
func OpenSerial(device string, baud int) (*SerialPort, error) {
	fd, err := syscall.Open(device, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}

	var t syscall.Termios
	ioctl(fd, TCGETS, uintptr(unsafe.Pointer(&t)))

	// Raw mode
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.ICRNL | syscall.INLCR |
		syscall.PARMRK | syscall.ISTRIP | syscall.IXON
	t.Oflag &^= syscall.OPOST
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARENB
	t.Cflag |= syscall.CS8 | syscall.CREAD | syscall.CLOCAL

	// Baud rate
	setBaud(&t, baud)

	// Timeout
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = 1

	ioctl(fd, TCSETS, uintptr(unsafe.Pointer(&t)))

	// Clear non-blocking using raw fcntl syscall
	flags, _, _ := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), F_GETFL, 0)
	syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), F_SETFL, flags&^syscall.O_NONBLOCK)

	return &SerialPort{fd: fd, open: true}, nil
}

// Read reads from serial (thread-safe)
func (p *SerialPort) Read(buf []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.open {
		return 0, fmt.Errorf("closed")
	}
	return syscall.Read(p.fd, buf)
}

// Write writes to serial (thread-safe)
func (p *SerialPort) Write(buf []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.open {
		return 0, fmt.Errorf("closed")
	}
	return syscall.Write(p.fd, buf)
}

// Close closes serial (thread-safe)
func (p *SerialPort) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.open {
		return nil
	}
	p.open = false
	return syscall.Close(p.fd)
}

// Drain discards pending input (thread-safe)
func (p *SerialPort) Drain() {
	p.mu.Lock()
	defer p.mu.Unlock()
	var buf [256]byte
	p.setTimeoutLocked(10)
	for {
		n, _ := syscall.Read(p.fd, buf[:])
		if n == 0 {
			break
		}
	}
}

// SetTimeout sets read timeout in ms (thread-safe)
func (p *SerialPort) SetTimeout(ms int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.setTimeoutLocked(ms)
}

// setTimeoutLocked internal version - caller must hold lock
func (p *SerialPort) setTimeoutLocked(ms int) {
	var t syscall.Termios
	ioctl(p.fd, TCGETS, uintptr(unsafe.Pointer(&t)))

	ds := (ms + 99) / 100
	if ds > 255 {
		ds = 255
	}
	t.Cc[syscall.VMIN] = 0
	t.Cc[syscall.VTIME] = uint8(ds)

	ioctl(p.fd, TCSETS, uintptr(unsafe.Pointer(&t)))
}

// ReadResponse reads complete AT response (thread-safe, atomic transaction)
func (p *SerialPort) ReadResponse(timeoutMs int) *Response {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.open {
		return &Response{Error: "port closed"}
	}

	// Set timeout
	p.setTimeoutLocked(timeoutMs)

	var result []byte
	buf := make([]byte, 256)
	start := time.Now()

	for {
		if time.Since(start) > time.Duration(timeoutMs)*time.Millisecond {
			return &Response{Error: "timeout"}
		}

		n, err := syscall.Read(p.fd, buf)
		if err != nil {
			return &Response{Error: err.Error()}
		}

		if n > 0 {
			result = append(result, buf[:n]...)

			// Check for complete response
			data := string(result)
			if containsCompleteResponse(data) {
				return &Response{Data: data}
			}
		}

		time.Sleep(1 * time.Millisecond)
	}
}

// containsCompleteResponse checks if data has OK/ERROR
func containsCompleteResponse(data string) bool {
	return contains(data, "\r\nOK") ||
		contains(data, "\r\nERROR") ||
		contains(data, "\r\n+CME ERROR") ||
		contains(data, "\r\n+CMS ERROR")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr || len(s) > 0 && findSubstr(s, substr))
}

func findSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func ioctl(fd int, req uint, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req), arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func setBaud(t *syscall.Termios, baud int) {
	var rate uint64
	switch baud {
	case 9600:
		rate = syscall.B9600
	case 19200:
		rate = syscall.B19200
	case 38400:
		rate = syscall.B38400
	case 57600:
		rate = syscall.B57600
	case 115200:
		rate = syscall.B115200
	default:
		rate = syscall.B115200
	}
	// Ispeed and Ospeed are uint64 on Linux
	t.Ispeed = rate
	t.Ospeed = rate
	// Cflag is uint32 on Linux
	t.Cflag &^= uint64(CBAUD)
	t.Cflag |= uint64(rate)
}
