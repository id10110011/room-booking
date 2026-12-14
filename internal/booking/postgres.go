package booking

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/lib/pq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type postgresStore struct{ db *sql.DB }

func NewPostgresServer(db *sql.DB) *Server {
	return &Server{store: postgresStore{db}}
}

func (s postgresStore) list(ctx context.Context) ([]room, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name FROM rooms ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rooms []room
	for rows.Next() {
		var r room
		if err := rows.Scan(&r.id, &r.name); err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
	}
	return rooms, rows.Err()
}

func (s postgresStore) create(ctx context.Context, b booking) (booking, error) {
	// PostgreSQL timestamps have microsecond precision.
	if b.startsAt.Nanosecond()%1000 != 0 || b.endsAt.Nanosecond()%1000 != 0 {
		return booking{}, status.Error(codes.InvalidArgument, "timestamps must have at most microsecond precision")
	}
	err := s.db.QueryRowContext(ctx, `
 INSERT INTO bookings(room_id, organizer, starts_at, ends_at)
 VALUES ($1,$2,$3,$4) RETURNING id`, b.roomID, b.organizer, b.startsAt, b.endsAt).Scan(&b.id)
	var pgErr *pq.Error
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23P01":
			return booking{}, errRoomBooked
		case "23503":
			return booking{}, errRoomNotFound
		}
	}
	return b, err
}

func (s postgresStore) get(ctx context.Context, id string) (booking, bool, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != id {
		return booking{}, false, nil
	}
	b := booking{id: id}
	err = s.db.QueryRowContext(ctx, `
 SELECT room_id, organizer, starts_at, ends_at FROM bookings WHERE id=$1`, n).
		Scan(&b.roomID, &b.organizer, &b.startsAt, &b.endsAt)
	if errors.Is(err, sql.ErrNoRows) {
		return booking{}, false, nil
	}
	return b, err == nil, err
}
