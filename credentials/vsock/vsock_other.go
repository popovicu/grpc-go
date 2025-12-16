//go:build !linux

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
	"errors"
	"net"

	"google.golang.org/grpc/credentials"
)

var errNotSupported = errors.New("vsock is only supported on Linux")

// Well-known CID values for vsock communication.
const (
	// CIDHypervisor is used to communicate with the hypervisor process.
	CIDHypervisor uint32 = 0
	// CIDLocal is used for local communication on the same machine (loopback).
	CIDLocal uint32 = 1
	// CIDHost is used to communicate with the host machine.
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
	return ""
}

// Listener is a vsock listener (not supported on this platform).
type Listener struct{}

// Accept is not supported on this platform.
func (l *Listener) Accept() (net.Conn, error) {
	return nil, errNotSupported
}

// Close is not supported on this platform.
func (l *Listener) Close() error {
	return errNotSupported
}

// Addr is not supported on this platform.
func (l *Listener) Addr() net.Addr {
	return &Addr{}
}

// Listen returns an error on non-Linux platforms.
func Listen(port uint32) (*Listener, error) {
	return nil, errNotSupported
}

// ListenCID returns an error on non-Linux platforms.
func ListenCID(cid, port uint32) (*Listener, error) {
	return nil, errNotSupported
}

// Dial returns an error on non-Linux platforms.
func Dial(cid, port uint32) (net.Conn, error) {
	return nil, errNotSupported
}

// DialContext returns an error on non-Linux platforms.
func DialContext(ctx context.Context, cid, port uint32) (net.Conn, error) {
	return nil, errNotSupported
}

// Dialer returns an error on non-Linux platforms.
func Dialer(ctx context.Context, addr string) (net.Conn, error) {
	return nil, errNotSupported
}

// ContextID returns an error on non-Linux platforms.
func ContextID() (uint32, error) {
	return 0, errNotSupported
}

// NewCredentials returns vsock credentials.
// On non-Linux platforms, this will fail during handshake.
func NewCredentials() credentials.TransportCredentials {
	return &vsockTC{}
}

type vsockTC struct{}

func (*vsockTC) Info() credentials.ProtocolInfo {
	return credentials.ProtocolInfo{SecurityProtocol: "vsock"}
}

func (*vsockTC) ClientHandshake(_ context.Context, _ string, conn net.Conn) (net.Conn, credentials.AuthInfo, error) {
	return nil, nil, errNotSupported
}

func (*vsockTC) ServerHandshake(conn net.Conn) (net.Conn, credentials.AuthInfo, error) {
	return nil, nil, errNotSupported
}

func (c *vsockTC) Clone() credentials.TransportCredentials {
	return &vsockTC{}
}

func (*vsockTC) OverrideServerName(string) error {
	return errNotSupported
}
