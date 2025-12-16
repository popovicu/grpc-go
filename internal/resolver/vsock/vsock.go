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

// Package vsock implements a resolver for vsock targets.
//
// The vsock scheme supports addresses in the format "vsock:cid:port", where
// cid is the context ID (uint32) and port is the port number (uint32).
//
// Common CID values:
//   - 0: Hypervisor
//   - 1: Local (loopback)
//   - 2: Host (use when guest dials host)
//
// Example addresses:
//   - vsock:2:1234    (connect to host on port 1234)
//   - vsock:3:5000    (connect to VM with CID 3 on port 5000)
package vsock

import (
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/grpc/internal/transport/networktype"
	"google.golang.org/grpc/resolver"
)

const scheme = "vsock"

type builder struct{}

func (b *builder) Build(target resolver.Target, cc resolver.ClientConn, _ resolver.BuildOptions) (resolver.Resolver, error) {
	if target.URL.Host != "" {
		return nil, fmt.Errorf("invalid (non-empty) authority: %v", target.URL.Host)
	}

	// The endpoint is expected to be in the format "cid:port"
	// For vsock:cid:port, the URL parsing puts "cid:port" in Opaque or Path
	endpoint := target.URL.Opaque
	if endpoint == "" {
		endpoint = target.URL.Path
		// Remove leading slash if present
		endpoint = strings.TrimPrefix(endpoint, "/")
	}

	// Validate the endpoint format
	parts := strings.Split(endpoint, ":")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid vsock endpoint %q: expected format cid:port", endpoint)
	}

	cid, err := strconv.ParseUint(parts[0], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid vsock CID %q: %v", parts[0], err)
	}

	port, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid vsock port %q: %v", parts[1], err)
	}

	// Store the address in format "cid:port" for the dialer
	addr := resolver.Address{Addr: fmt.Sprintf("%d:%d", cid, port)}
	cc.UpdateState(resolver.State{Addresses: []resolver.Address{networktype.Set(addr, "vsock")}})
	return &nopResolver{}, nil
}

func (b *builder) Scheme() string {
	return scheme
}

func (b *builder) OverrideAuthority(resolver.Target) string {
	return "localhost"
}

type nopResolver struct{}

func (*nopResolver) ResolveNow(resolver.ResolveNowOptions) {}

func (*nopResolver) Close() {}

func init() {
	resolver.Register(&builder{})
}
