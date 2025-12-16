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
	"net"
	"testing"
	"time"

	"google.golang.org/grpc/credentials"
)

// mockConn is a mock net.Conn for testing.
type mockConn struct {
	localAddr  net.Addr
	remoteAddr net.Addr
}

func (m *mockConn) Read(b []byte) (n int, err error)   { return 0, nil }
func (m *mockConn) Write(b []byte) (n int, err error)  { return len(b), nil }
func (m *mockConn) Close() error                       { return nil }
func (m *mockConn) LocalAddr() net.Addr                { return m.localAddr }
func (m *mockConn) RemoteAddr() net.Addr               { return m.remoteAddr }
func (m *mockConn) SetDeadline(t time.Time) error      { return nil }
func (m *mockConn) SetReadDeadline(t time.Time) error  { return nil }
func (m *mockConn) SetWriteDeadline(t time.Time) error { return nil }

func TestVsockCredentials(t *testing.T) {
	tc := NewCredentials()

	// Test Info
	info := tc.Info()
	if info.SecurityProtocol != "vsock" {
		t.Errorf("Info().SecurityProtocol = %q, want %q", info.SecurityProtocol, "vsock")
	}

	// Test Clone
	cloned := tc.Clone()
	if cloned == tc {
		t.Error("Clone() returned same instance")
	}
	clonedInfo := cloned.Info()
	if clonedInfo.SecurityProtocol != info.SecurityProtocol {
		t.Errorf("Cloned Info().SecurityProtocol = %q, want %q", clonedInfo.SecurityProtocol, info.SecurityProtocol)
	}

	// Test OverrideServerName
	if err := tc.OverrideServerName("testserver"); err != nil {
		t.Errorf("OverrideServerName() error = %v", err)
	}
	if tc.Info().ServerName != "testserver" {
		t.Errorf("Info().ServerName = %q, want %q", tc.Info().ServerName, "testserver")
	}
}

func TestVsockCredentialsHandshakeWithVsockConn(t *testing.T) {
	tc := NewCredentials()

	// Create a mock vsock connection
	conn := &mockConn{
		localAddr:  &Addr{CID: 1, Port: 1234},
		remoteAddr: &Addr{CID: 2, Port: 5678},
	}

	// Test ClientHandshake
	ctx := context.Background()
	newConn, authInfo, err := tc.ClientHandshake(ctx, "", conn)
	if err != nil {
		t.Errorf("ClientHandshake() error = %v", err)
	}
	if newConn != conn {
		t.Error("ClientHandshake() returned different connection")
	}
	if authInfo.AuthType() != "vsock" {
		t.Errorf("AuthType() = %q, want %q", authInfo.AuthType(), "vsock")
	}

	// Check security level
	if commonInfo, ok := authInfo.(interface{ GetCommonAuthInfo() credentials.CommonAuthInfo }); ok {
		if commonInfo.GetCommonAuthInfo().SecurityLevel != credentials.PrivacyAndIntegrity {
			t.Errorf("SecurityLevel = %v, want %v", commonInfo.GetCommonAuthInfo().SecurityLevel, credentials.PrivacyAndIntegrity)
		}
	}

	// Test ServerHandshake
	newConn, authInfo, err = tc.ServerHandshake(conn)
	if err != nil {
		t.Errorf("ServerHandshake() error = %v", err)
	}
	if newConn != conn {
		t.Error("ServerHandshake() returned different connection")
	}
	if authInfo.AuthType() != "vsock" {
		t.Errorf("AuthType() = %q, want %q", authInfo.AuthType(), "vsock")
	}
}

func TestVsockCredentialsHandshakeWithNonVsockConn(t *testing.T) {
	tc := NewCredentials()

	// Create a mock TCP connection
	tcpAddr := &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1234}
	conn := &mockConn{
		localAddr:  tcpAddr,
		remoteAddr: tcpAddr,
	}

	// Test ClientHandshake - should fail for non-vsock connection
	ctx := context.Background()
	_, _, err := tc.ClientHandshake(ctx, "", conn)
	if err == nil {
		t.Error("ClientHandshake() should fail for non-vsock connection")
	}

	// Test ServerHandshake - should fail for non-vsock connection
	_, _, err = tc.ServerHandshake(conn)
	if err == nil {
		t.Error("ServerHandshake() should fail for non-vsock connection")
	}
}

func TestParseAddr(t *testing.T) {
	tests := []struct {
		name    string
		addr    string
		wantCID uint32
		wantPort uint32
		wantErr bool
	}{
		{
			name:    "valid address",
			addr:    "2:1234",
			wantCID: 2,
			wantPort: 1234,
		},
		{
			name:    "max values",
			addr:    "4294967295:4294967295",
			wantCID: 4294967295,
			wantPort: 4294967295,
		},
		{
			name:    "missing port",
			addr:    "2",
			wantErr: true,
		},
		{
			name:    "invalid CID",
			addr:    "abc:1234",
			wantErr: true,
		},
		{
			name:    "invalid port",
			addr:    "2:abc",
			wantErr: true,
		},
		{
			name:    "empty string",
			addr:    "",
			wantErr: true,
		},
		{
			name:    "too many parts",
			addr:    "1:2:3",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cid, port, err := parseAddr(tt.addr)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseAddr(%q) error = %v, wantErr %v", tt.addr, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if cid != tt.wantCID {
					t.Errorf("parseAddr(%q) cid = %v, want %v", tt.addr, cid, tt.wantCID)
				}
				if port != tt.wantPort {
					t.Errorf("parseAddr(%q) port = %v, want %v", tt.addr, port, tt.wantPort)
				}
			}
		})
	}
}

func TestAddr(t *testing.T) {
	addr := &Addr{CID: 2, Port: 1234}

	if addr.Network() != "vsock" {
		t.Errorf("Network() = %q, want %q", addr.Network(), "vsock")
	}

	if addr.String() != "2:1234" {
		t.Errorf("String() = %q, want %q", addr.String(), "2:1234")
	}
}

func TestCIDConstants(t *testing.T) {
	if CIDHypervisor != 0 {
		t.Errorf("CIDHypervisor = %d, want 0", CIDHypervisor)
	}
	if CIDLocal != 1 {
		t.Errorf("CIDLocal = %d, want 1", CIDLocal)
	}
	if CIDHost != 2 {
		t.Errorf("CIDHost = %d, want 2", CIDHost)
	}
	if CIDAny != 0xffffffff {
		t.Errorf("CIDAny = %d, want %d", CIDAny, 0xffffffff)
	}
	if PortAny != 0xffffffff {
		t.Errorf("PortAny = %d, want %d", PortAny, 0xffffffff)
	}
}
