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

// Package vsock provides vsock transport support for gRPC.
//
// Vsock (VM sockets) enables communication between virtual machines and
// the host they are running on. This package provides:
//   - A custom dialer for vsock connections (use with grpc.WithContextDialer)
//   - A listener for vsock connections (use with grpc.Server.Serve)
//   - Transport credentials for vsock (provides PrivacyAndIntegrity security level)
//
// # Client Usage
//
//	import (
//	    "google.golang.org/grpc"
//	    "google.golang.org/grpc/credentials/vsock"
//	    _ "google.golang.org/grpc/internal/resolver/vsock" // Register vsock resolver
//	)
//
//	conn, err := grpc.NewClient("vsock:2:1234",
//	    grpc.WithContextDialer(vsock.Dialer),
//	    grpc.WithTransportCredentials(vsock.NewCredentials()))
//
// # Server Usage
//
//	lis, err := vsock.Listen(1234)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	s := grpc.NewServer(grpc.Creds(vsock.NewCredentials()))
//	s.Serve(lis)
//
// # Common CID Values
//
//   - CIDHypervisor (0): Communicate with the hypervisor process
//   - CIDLocal (1): Loopback, same machine
//   - CIDHost (2): Communicate with host machine (use when guest dials host)
//
// # Experimental
//
// Notice: This package is EXPERIMENTAL and may be changed or removed in a
// later release.
package vsock
