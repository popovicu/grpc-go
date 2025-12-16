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

// Binary server is an example server listening for gRPC connections on a vsock.
//
// Vsock (VM sockets) enables communication between virtual machines and their
// host. This example demonstrates how to create a gRPC server that listens for
// connections over vsock.
//
// To test this, you'll need to run the server inside a VM and the client on
// the host (or vice versa). The VM and host must both support virtio-vsock.
//
// Requirements:
//   - Linux kernel 4.8+ on both host and guest
//   - QEMU 2.8+ with virtio-vsock device enabled
//   - The vhost_vsock kernel module loaded on the host
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/vsock"

	pb "google.golang.org/grpc/examples/features/proto/echo"
)

var port = flag.Uint("port", 1234, "The vsock port to listen on")

type ecServer struct {
	pb.UnimplementedEchoServer
	port uint32
}

func (s *ecServer) UnaryEcho(_ context.Context, req *pb.EchoRequest) (*pb.EchoResponse, error) {
	return &pb.EchoResponse{Message: fmt.Sprintf("%s (from vsock port %d)", req.Message, s.port)}, nil
}

func main() {
	flag.Parse()

	// Create a vsock listener
	lis, err := vsock.Listen(uint32(*port))
	if err != nil {
		log.Fatalf("vsock.Listen(%d) failed: %v", *port, err)
	}

	// Get the local CID for logging
	cid, err := vsock.ContextID()
	if err != nil {
		log.Printf("Warning: could not get local CID: %v", err)
		cid = 0
	}

	s := grpc.NewServer(grpc.Creds(vsock.NewCredentials()))
	pb.RegisterEchoServer(s, &ecServer{port: uint32(*port)})

	log.Printf("Serving on vsock CID %d, port %d", cid, *port)
	log.Printf("Clients can connect using: vsock:%d:%d", cid, *port)

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
