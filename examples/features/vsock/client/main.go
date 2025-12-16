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

// Binary client is an example client which dials a server on a vsock.
//
// Vsock (VM sockets) enables communication between virtual machines and their
// host. This example demonstrates how to create a gRPC client that connects
// over vsock.
//
// Common CID values:
//   - 0: Hypervisor
//   - 1: Local (loopback on same machine)
//   - 2: Host (use from guest to connect to host)
//   - 3+: Guest VMs
//
// To test this, run the server in a VM and the client on the host with CID=3
// (or whatever CID the VM has), or run the server on the host and the client
// in a VM with CID=2 (host).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/vsock"

	// Import the vsock resolver
	_ "google.golang.org/grpc/internal/resolver/vsock"

	ecpb "google.golang.org/grpc/examples/features/proto/echo"
)

var (
	cid  = flag.Uint("cid", 2, "The vsock CID to connect to (2 = host)")
	port = flag.Uint("port", 1234, "The vsock port to connect to")
)

func callUnaryEcho(c ecpb.EchoClient, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := c.UnaryEcho(ctx, &ecpb.EchoRequest{Message: message})
	if err != nil {
		log.Fatalf("could not echo: %v", err)
	}
	fmt.Println(r.Message)
}

func makeRPCs(cc *grpc.ClientConn, n int) {
	hwc := ecpb.NewEchoClient(cc)
	for i := 0; i < n; i++ {
		callUnaryEcho(hwc, "this is examples/vsock")
	}
}

func main() {
	flag.Parse()

	// Create the vsock target address in format "vsock:cid:port"
	sockAddr := fmt.Sprintf("vsock:%d:%d", *cid, *port)

	// Create a gRPC client connection using the vsock dialer
	cc, err := grpc.NewClient(sockAddr,
		grpc.WithContextDialer(vsock.Dialer),
		grpc.WithTransportCredentials(vsock.NewCredentials()))
	if err != nil {
		log.Fatalf("grpc.NewClient(%q) failed: %v", sockAddr, err)
	}
	defer cc.Close()

	fmt.Printf("--- calling echo.Echo/UnaryEcho to %s\n", sockAddr)
	makeRPCs(cc, 10)
	fmt.Println()
}
