BEGIN;
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE rooms (
    id text PRIMARY KEY,
    name text NOT NULL
);

INSERT INTO rooms VALUES ('atlas', 'Атлас'), ('orbit', 'Орбита');

CREATE TABLE bookings (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_id text NOT NULL REFERENCES rooms(id),
    organizer text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    CHECK (starts_at < ends_at),
    CONSTRAINT no_overlap EXCLUDE USING gist (
        room_id WITH =,
        tstzrange(starts_at, ends_at, '[)') WITH &&
    )
);
COMMIT;
