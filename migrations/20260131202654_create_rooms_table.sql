-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE IF NOT EXISTS rooms
(
    id         SERIAL PRIMARY KEY,

    name       VARCHAR(100) NOT NULL UNIQUE,

    capacity   INTEGER      NOT NULL CHECK (capacity > 0),

    floor      INTEGER      NOT NULL,

    equipment  TEXT[]       NOT NULL DEFAULT ARRAY []::TEXT[],

    status     INTEGER      NOT NULL DEFAULT 1,

    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users
(
    id       UUID PRIMARY KEY,

    email    VARCHAR(255) UNIQUE NOT NULL,

    role     VARCHAR(50)         NOT NULL,

    password VARCHAR(255)        NOT NULL
);

CREATE TABLE IF NOT EXISTS bookings
(
    id              UUID PRIMARY KEY,

    room_id         INTEGER      NOT NULL REFERENCES rooms (id),

    user_id         UUID         NOT NULL REFERENCES users (id),

    title           VARCHAR(255) NOT NULL,

    description     TEXT         NOT NULL DEFAULT '',

    start_time      timestamp    NOT NULL,

    end_time        timestamp    NOT NULL,

    status          VARCHAR(20)  NOT NULL
        CHECK (status IN ('pending', 'active', 'canceled', 'completed')),


    attendees_count INTEGER      NOT NULL DEFAULT 1,

    created_at      timestamp    NOT NULL DEFAULT NOW(),

    updated_at      timestamp    NOT NULL DEFAULT NOW(),

    version         INTEGER      NOT NULL DEFAULT 0,

    CONSTRAINT bookings_time_check
        CHECK (end_time > start_time),

    time_range      TSRANGE GENERATED ALWAYS AS
        (tsrange(start_time, end_time, '[)')) STORED
);

CREATE TABLE IF NOT EXISTS equipment
(
    id           UUID PRIMARY KEY      DEFAULT gen_random_uuid(),

    name         VARCHAR(100) NOT NULL UNIQUE,

    description  TEXT,

    is_available BOOLEAN      NOT NULL DEFAULT TRUE
);

-- idx_bookings_room_time
CREATE INDEX idx_bookings_room_time
    ON bookings (room_id, start_time, end_time)
    WHERE status IN ('pending', 'active');

-- idx_bookings_user
CREATE INDEX idx_bookings_user
    ON bookings (user_id, start_time DESC);

-- idx_bookings_room_status
CREATE INDEX idx_bookings_room_status
    ON bookings (room_id, status);

-- idx_rooms_active
CREATE INDEX idx_rooms_active
    ON rooms (status)
    WHERE status = 1;

-- idx_bookings_time_range (GiST)
CREATE INDEX idx_bookings_time_range
    ON bookings USING GIST (room_id, time_range)
    WHERE status IN ('pending', 'active');


-- +goose Down
DROP INDEX IF EXISTS idx_bookings_time_range;
DROP INDEX IF EXISTS idx_rooms_active;
DROP INDEX IF EXISTS idx_bookings_room_status;
DROP INDEX IF EXISTS idx_bookings_user;
DROP INDEX IF EXISTS idx_bookings_room_time;

DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS equipment;

DROP EXTENSION IF EXISTS btree_gist;
DROP EXTENSION IF EXISTS pgcrypto;