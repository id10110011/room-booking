package booking

import (
	"context"
	"errors"
	"strings"

	bookingv1 "example.com/room-booking/api/booking/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	bookingv1.UnimplementedBookingServiceServer
	store interface {
		list(context.Context) ([]room, error)
		create(context.Context, booking) (booking, error)
		get(context.Context, string) (booking, bool, error)
	}
}

func NewServer() *Server {
	return &Server{store: newMemoryStore()}
}

func (s *Server) ListRooms(ctx context.Context, _ *bookingv1.ListRoomsRequest) (*bookingv1.ListRoomsResponse, error) {
	response := &bookingv1.ListRoomsResponse{}
	rooms, err := s.store.list(ctx)
	if err != nil {
		return nil, storageError(ctx, err)
	}
	for _, r := range rooms {
		response.Rooms = append(response.Rooms, &bookingv1.Room{Id: r.id, Name: r.name})
	}
	return response, nil
}

func (s *Server) CreateBooking(ctx context.Context, req *bookingv1.CreateBookingRequest) (*bookingv1.CreateBookingResponse, error) {
	roomID := strings.TrimSpace(req.GetRoomId())
	organizer := strings.TrimSpace(req.GetOrganizer())
	if roomID == "" || organizer == "" {
		return nil, status.Error(codes.InvalidArgument, "room_id and organizer are required")
	}

	if err := req.GetStartsAt().CheckValid(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "starts_at must be a valid timestamp")
	}
	if err := req.GetEndsAt().CheckValid(); err != nil {
		return nil, status.Error(codes.InvalidArgument, "ends_at must be a valid timestamp")
	}
	startsAt, endsAt := req.GetStartsAt().AsTime(), req.GetEndsAt().AsTime()
	if !startsAt.Before(endsAt) {
		return nil, status.Error(codes.InvalidArgument, "ends_at must be later than starts_at")
	}

	created, err := s.store.create(ctx, booking{
		roomID:    roomID,
		organizer: organizer,
		startsAt:  startsAt,
		endsAt:    endsAt,
	})
	switch {
	case errors.Is(err, errRoomNotFound):
		return nil, status.Error(codes.NotFound, err.Error())
	case errors.Is(err, errRoomBooked):
		return nil, status.Error(codes.AlreadyExists, err.Error())
	case err != nil:
		return nil, storageError(ctx, err)
	}

	return &bookingv1.CreateBookingResponse{Booking: toProto(created)}, nil
}

func (s *Server) GetBooking(ctx context.Context, req *bookingv1.GetBookingRequest) (*bookingv1.GetBookingResponse, error) {
	id := strings.TrimSpace(req.GetBookingId())
	if id == "" {
		return nil, status.Error(codes.InvalidArgument, "booking_id is required")
	}

	found, ok, err := s.store.get(ctx, id)
	if err != nil {
		return nil, storageError(ctx, err)
	}
	if !ok {
		return nil, status.Error(codes.NotFound, "booking not found")
	}
	return &bookingv1.GetBookingResponse{Booking: toProto(found)}, nil
}

func toProto(b booking) *bookingv1.Booking {
	return &bookingv1.Booking{
		Id:        b.id,
		RoomId:    b.roomID,
		Organizer: b.organizer,
		StartsAt:  timestamppb.New(b.startsAt),
		EndsAt:    timestamppb.New(b.endsAt),
	}
}

func storageError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return status.FromContextError(ctx.Err()).Err()
	}
	if status.Code(err) == codes.InvalidArgument {
		return err
	}
	return status.Error(codes.Internal, "storage operation failed")
}
