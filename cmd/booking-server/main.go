package main

import (
	"flag"
	"log"
	"net"

	bookingv1 "example.com/room-booking/api/booking/v1"
	"example.com/room-booking/internal/booking"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:50051", "gRPC listen address")
	flag.Parse()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()
	bookingv1.RegisterBookingServiceServer(server, booking.NewServer())
	reflection.Register(server)

	log.Printf("booking gRPC server listening on %s", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
