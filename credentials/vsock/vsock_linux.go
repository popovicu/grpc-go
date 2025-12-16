//go:build linux

/*
 *
 * Copyright 2025 gRPC authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package vsock

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"google.golang.org/grpc/credentials"
)

// Well-known CID values for vsock communication.
const (
	// CIDHypervisor is used to communicate with the hypervisor process.
	CIDHypervisor uint32 = 0
	// CIDLocal is used for local communication on the same machine (loopback).
	CIDLocal uint32 = 1
	// CIDHost is used to communicate with the host machine.
	// Use this when a guest VM wants to dial the host.
	CIDHost uint32 = 2
	// CIDAny can be used to bind to any CID when listening.
	CIDAny uint32 = 0xffffffff
	// PortAny can be used to bind to any available port when listening.
	PortAny uint32 = 0xffffffff
)

// Addr represents a vsock address.
type Addr struct {
	CID  uint32
	Port uint32
}

// Network returns the network type.
func (a *Addr) Network() string {
	return "vsock"
}

// String returns a string representation of the address.
func (a *Addr) String() string {
	return fmt.Sprintf("%d:%d", a.CID, a.Port)
}

// Conn is a vsock connection that implements net.Conn.
type Conn struct {
	fd         int
	localAddr  *Addr
	remoteAddr *Addr
}

// Read reads data from the connection.
func (c *Conn) Read(b []byte) (int, error) {
	return unix.Read(c.fd, b)
}

// Write writes data to the connection.
func (c *Conn) Write(b []byte) (int, error) {
	return unix.Write(c.fd, b)
}

// Close closes the connection.
func (c *Conn) Close() error {
	return unix.Close(c.fd)
}

// LocalAddr returns the local address of the connection.
func (c *Conn) LocalAddr() net.Addr {
	return c.localAddr
}

// RemoteAddr returns the remote address of the connection.
func (c *Conn) RemoteAddr() net.Addr {
	return c.remoteAddr
}

// SetDeadline sets the read and write deadlines.
func (c *Conn) SetDeadline(t time.Time) error {
	if err := c.SetReadDeadline(t); err != nil {
		return err
	}
	return c.SetWriteDeadline(t)
}

// SetReadDeadline sets the read deadline.
func (c *Conn) SetReadDeadline(t time.Time) error {
	return setDeadline(c.fd, unix.SO_RCVTIMEO, t)
}

// SetWriteDeadline sets the write deadline.
func (c *Conn) SetWriteDeadline(t time.Time) error {
	return setDeadline(c.fd, unix.SO_SNDTIMEO, t)
}

func setDeadline(fd int, opt int, t time.Time) error {
	var tv unix.Timeval
	if !t.IsZero() {
		d := time.Until(t)
		if d <= 0 {
			d = time.Microsecond
		}
		tv = unix.NsecToTimeval(d.Nanoseconds())
	}
	return unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, opt, &tv)
}

// Listener is a vsock listener that implements net.Listener.
type Listener struct {
	fd   int
	addr *Addr
}

// Accept accepts a new connection.
func (l *Listener) Accept() (net.Conn, error) {
	nfd, sa, err := unix.Accept(l.fd)
	if err != nil {
		return nil, err
	}

	rsa, ok := sa.(*unix.SockaddrVM)
	if !ok {
		unix.Close(nfd)
		return nil, fmt.Errorf("vsock: unexpected sockaddr type: %T", sa)
	}

	return &Conn{
		fd:         nfd,
		localAddr:  l.addr,
		remoteAddr: &Addr{CID: rsa.CID, Port: rsa.Port},
	}, nil
}

// Close closes the listener.
func (l *Listener) Close() error {
	return unix.Close(l.fd)
}

// Addr returns the listener's address.
func (l *Listener) Addr() net.Addr {
	return l.addr
}

// Listen creates a new vsock listener on the specified port.
// Use PortAny (0xffffffff) to let the kernel assign an available port.
func Listen(port uint32) (*Listener, error) {
	return ListenCID(CIDAny, port)
}

// ListenCID creates a new vsock listener with a specific CID and port.
func ListenCID(cid, port uint32) (*Listener, error) {
	fd, err := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("vsock: failed to create socket: %w", err)
	}

	sa := &unix.SockaddrVM{
		CID:  cid,
		Port: port,
	}

	if err := unix.Bind(fd, sa); err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: failed to bind: %w", err)
	}

	if err := unix.Listen(fd, syscall.SOMAXCONN); err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: failed to listen: %w", err)
	}

	// Get the actual bound address (in case port was PortAny)
	boundSA, err := unix.Getsockname(fd)
	if err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: failed to get socket name: %w", err)
	}

	boundVSA, ok := boundSA.(*unix.SockaddrVM)
	if !ok {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: unexpected sockaddr type: %T", boundSA)
	}

	return &Listener{
		fd:   fd,
		addr: &Addr{CID: boundVSA.CID, Port: boundVSA.Port},
	}, nil
}

// Dial dials a vsock connection to the specified CID and port.
func Dial(cid, port uint32) (*Conn, error) {
	return DialContext(context.Background(), cid, port)
}

// DialContext dials a vsock connection with context support.
func DialContext(ctx context.Context, cid, port uint32) (*Conn, error) {
	fd, err := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("vsock: failed to create socket: %w", err)
	}

	// Set non-blocking for context deadline support
	if err := unix.SetNonblock(fd, true); err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: failed to set non-blocking: %w", err)
	}

	sa := &unix.SockaddrVM{
		CID:  cid,
		Port: port,
	}

	err = unix.Connect(fd, sa)
	if err != nil {
		if err != unix.EINPROGRESS {
			unix.Close(fd)
			return nil, fmt.Errorf("vsock: failed to connect: %w", err)
		}

		// Wait for connection to complete or context to be done
		if err := waitForConnect(ctx, fd); err != nil {
			unix.Close(fd)
			return nil, err
		}
	}

	// Set back to blocking mode
	if err := unix.SetNonblock(fd, false); err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: failed to set blocking: %w", err)
	}

	// Get local address
	localSA, err := unix.Getsockname(fd)
	if err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: failed to get socket name: %w", err)
	}

	localVSA, ok := localSA.(*unix.SockaddrVM)
	if !ok {
		unix.Close(fd)
		return nil, fmt.Errorf("vsock: unexpected sockaddr type: %T", localSA)
	}

	return &Conn{
		fd:         fd,
		localAddr:  &Addr{CID: localVSA.CID, Port: localVSA.Port},
		remoteAddr: &Addr{CID: cid, Port: port},
	}, nil
}

func waitForConnect(ctx context.Context, fd int) error {
	// Create an epoll instance
	epfd, err := unix.EpollCreate1(unix.EPOLL_CLOEXEC)
	if err != nil {
		return fmt.Errorf("vsock: epoll_create1 failed: %w", err)
	}
	defer unix.Close(epfd)

	// Register the socket for write events (connection complete)
	event := unix.EpollEvent{
		Events: unix.EPOLLOUT | unix.EPOLLERR | unix.EPOLLHUP,
		Fd:     int32(fd),
	}
	if err := unix.EpollCtl(epfd, unix.EPOLL_CTL_ADD, fd, &event); err != nil {
		return fmt.Errorf("vsock: epoll_ctl failed: %w", err)
	}

	// Calculate timeout
	var timeoutMs int
	if deadline, ok := ctx.Deadline(); ok {
		d := time.Until(deadline)
		if d <= 0 {
			return context.DeadlineExceeded
		}
		timeoutMs = int(d.Milliseconds())
	} else {
		timeoutMs = -1 // Wait indefinitely
	}

	events := make([]unix.EpollEvent, 1)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, err := unix.EpollWait(epfd, events, timeoutMs)
		if err != nil {
			if err == unix.EINTR {
				continue
			}
			return fmt.Errorf("vsock: epoll_wait failed: %w", err)
		}
		if n == 0 {
			return context.DeadlineExceeded
		}

		// Check for errors
		if events[0].Events&(unix.EPOLLERR|unix.EPOLLHUP) != 0 {
			// Get the actual error
			errval, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_ERROR)
			if err != nil {
				return fmt.Errorf("vsock: connection failed: %w", err)
			}
			if errval != 0 {
				return fmt.Errorf("vsock: connection failed: %v", syscall.Errno(errval))
			}
		}

		if events[0].Events&unix.EPOLLOUT != 0 {
			return nil
		}
	}
}

// Dialer is a context dialer function that can be used with grpc.WithContextDialer.
// It parses the address in "cid:port" format and dials the vsock connection.
func Dialer(ctx context.Context, addr string) (net.Conn, error) {
	cid, port, err := parseAddr(addr)
	if err != nil {
		return nil, err
	}
	return DialContext(ctx, cid, port)
}

// parseAddr parses a vsock address in "cid:port" format.
func parseAddr(addr string) (cid, port uint32, err error) {
	parts := strings.Split(addr, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("vsock: invalid address format %q, expected cid:port", addr)
	}

	cidVal, err := strconv.ParseUint(parts[0], 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("vsock: invalid CID %q: %w", parts[0], err)
	}

	portVal, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("vsock: invalid port %q: %w", parts[1], err)
	}

	return uint32(cidVal), uint32(portVal), nil
}

// ContextID returns the local vsock context ID.
func ContextID() (uint32, error) {
	f, err := unix.Open("/dev/vsock", unix.O_RDONLY, 0)
	if err != nil {
		return 0, fmt.Errorf("vsock: failed to open /dev/vsock: %w", err)
	}
	defer unix.Close(f)

	// IOCTL_VM_SOCKETS_GET_LOCAL_CID = 0x7b9
	cid, err := unix.IoctlGetInt(f, 0x7b9)
	if err != nil {
		return 0, fmt.Errorf("vsock: failed to get local CID: %w", err)
	}
	return uint32(cid), nil
}

// info contains the auth information for a vsock connection.
type info struct {
	credentials.CommonAuthInfo
}

// AuthType returns the type of info as a string.
func (info) AuthType() string {
	return "vsock"
}

// ValidateAuthority allows any value to be overridden for the :authority header.
func (info) ValidateAuthority(string) error {
	return nil
}

// vsockTC is the credentials for vsock connections.
type vsockTC struct {
	info credentials.ProtocolInfo
}

// Info returns protocol info.
func (c *vsockTC) Info() credentials.ProtocolInfo {
	return c.info
}

// ClientHandshake performs the client-side handshake.
// For vsock, this simply verifies the connection is a vsock connection.
func (*vsockTC) ClientHandshake(_ context.Context, _ string, conn net.Conn) (net.Conn, credentials.AuthInfo, error) {
	if conn.RemoteAddr().Network() != "vsock" {
		return nil, nil, fmt.Errorf("vsock credentials require vsock connection, got %q", conn.RemoteAddr().Network())
	}
	// Vsock provides privacy and integrity since it's a direct hypervisor-mediated channel
	return conn, info{credentials.CommonAuthInfo{SecurityLevel: credentials.PrivacyAndIntegrity}}, nil
}

// ServerHandshake performs the server-side handshake.
func (*vsockTC) ServerHandshake(conn net.Conn) (net.Conn, credentials.AuthInfo, error) {
	if conn.RemoteAddr().Network() != "vsock" {
		return nil, nil, fmt.Errorf("vsock credentials require vsock connection, got %q", conn.RemoteAddr().Network())
	}
	return conn, info{credentials.CommonAuthInfo{SecurityLevel: credentials.PrivacyAndIntegrity}}, nil
}

// Clone makes a copy of vsock credentials.
func (c *vsockTC) Clone() credentials.TransportCredentials {
	return &vsockTC{info: c.info}
}

// OverrideServerName overrides the server name used to verify the hostname.
// Since vsock doesn't use TLS, this just stores the value.
func (c *vsockTC) OverrideServerName(serverNameOverride string) error {
	c.info.ServerName = serverNameOverride
	return nil
}

// NewCredentials returns vsock credentials implementing credentials.TransportCredentials.
// Vsock connections are considered to have PrivacyAndIntegrity security level
// since communication happens over a dedicated hypervisor-mediated channel.
func NewCredentials() credentials.TransportCredentials {
	return &vsockTC{
		info: credentials.ProtocolInfo{
			SecurityProtocol: "vsock",
		},
	}
}
