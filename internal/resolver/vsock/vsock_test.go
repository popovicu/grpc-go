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
	"testing"

	"google.golang.org/grpc/internal/transport/networktype"
	"google.golang.org/grpc/resolver"
)

type testClientConn struct {
	resolver.ClientConn
	state resolver.State
}

func (t *testClientConn) UpdateState(s resolver.State) error {
	t.state = s
	return nil
}

func (t *testClientConn) ReportError(error) {}

func TestVsockResolver(t *testing.T) {
	tests := []struct {
		name        string
		target      string
		wantAddr    string
		wantNetwork string
		wantErr     bool
	}{
		{
			name:        "valid host CID and port",
			target:      "vsock:2:1234",
			wantAddr:    "2:1234",
			wantNetwork: "vsock",
		},
		{
			name:        "valid hypervisor CID",
			target:      "vsock:0:5000",
			wantAddr:    "0:5000",
			wantNetwork: "vsock",
		},
		{
			name:        "valid local CID",
			target:      "vsock:1:8080",
			wantAddr:    "1:8080",
			wantNetwork: "vsock",
		},
		{
			name:        "valid guest CID",
			target:      "vsock:3:9000",
			wantAddr:    "3:9000",
			wantNetwork: "vsock",
		},
		{
			name:        "max CID value",
			target:      "vsock:4294967295:65535",
			wantAddr:    "4294967295:65535",
			wantNetwork: "vsock",
		},
		{
			name:    "missing port",
			target:  "vsock:2",
			wantErr: true,
		},
		{
			name:    "invalid CID - negative",
			target:  "vsock:-1:1234",
			wantErr: true,
		},
		{
			name:    "invalid CID - not a number",
			target:  "vsock:abc:1234",
			wantErr: true,
		},
		{
			name:    "invalid port - not a number",
			target:  "vsock:2:abc",
			wantErr: true,
		},
		{
			name:    "invalid CID - overflow",
			target:  "vsock:4294967296:1234",
			wantErr: true,
		},
		{
			name:    "invalid port - overflow",
			target:  "vsock:2:4294967296",
			wantErr: true,
		},
		{
			name:    "empty endpoint",
			target:  "vsock:",
			wantErr: true,
		},
		{
			name:    "too many colons",
			target:  "vsock:2:1234:extra",
			wantErr: true,
		},
	}

	b := &builder{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cc := &testClientConn{}
			target := resolver.Target{}
			target.URL.Scheme = "vsock"

			// Parse the target to extract the endpoint
			// The format is "vsock:cid:port" which becomes Opaque="cid:port"
			if len(tt.target) > 6 { // len("vsock:") = 6
				target.URL.Opaque = tt.target[6:]
			}

			r, err := b.Build(target, cc, resolver.BuildOptions{})
			if (err != nil) != tt.wantErr {
				t.Errorf("Build() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if r == nil {
				t.Error("Build() returned nil resolver")
				return
			}

			if len(cc.state.Addresses) != 1 {
				t.Errorf("got %d addresses, want 1", len(cc.state.Addresses))
				return
			}

			addr := cc.state.Addresses[0]
			if addr.Addr != tt.wantAddr {
				t.Errorf("got address %q, want %q", addr.Addr, tt.wantAddr)
			}

			network, ok := networktype.Get(addr)
			if !ok {
				t.Error("network type not set")
				return
			}
			if network != tt.wantNetwork {
				t.Errorf("got network %q, want %q", network, tt.wantNetwork)
			}

			r.Close()
		})
	}
}

func TestVsockResolverScheme(t *testing.T) {
	b := &builder{}
	if got := b.Scheme(); got != "vsock" {
		t.Errorf("Scheme() = %q, want %q", got, "vsock")
	}
}

func TestVsockResolverOverrideAuthority(t *testing.T) {
	b := &builder{}
	if got := b.OverrideAuthority(resolver.Target{}); got != "localhost" {
		t.Errorf("OverrideAuthority() = %q, want %q", got, "localhost")
	}
}

func TestVsockResolverNonEmptyAuthority(t *testing.T) {
	b := &builder{}
	cc := &testClientConn{}
	target := resolver.Target{}
	target.URL.Host = "someauthority"
	target.URL.Opaque = "2:1234"

	_, err := b.Build(target, cc, resolver.BuildOptions{})
	if err == nil {
		t.Error("Build() with non-empty authority should return error")
	}
}

func TestNopResolver(t *testing.T) {
	r := &nopResolver{}

	// These should not panic
	r.ResolveNow(resolver.ResolveNowOptions{})
	r.Close()
}
