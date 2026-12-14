package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"net"
	"os"
	"time"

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

	service := booking.NewServer()
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err = db.ExecContext(ctx, "SELECT 1 FROM rooms, bookings LIMIT 0")
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		service = booking.NewPostgresServer(db)
		log.Print("storage: PostgreSQL")
	} else {
		log.Print("storage: memory")
	}
	server := grpc.NewServer()
	bookingv1.RegisterBookingServiceServer(server, service)
	reflection.Register(server)

	log.Printf("booking gRPC server listening on %s", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
