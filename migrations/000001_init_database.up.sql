CREATE TABLE devices
(
    uid TEXT PRIMARY KEY,
    secret TEXT,
    col int,
    row int,
    created_at timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL,
    UNIQUE (col, row)
);

CREATE TABLE devices_status_history
(
    id         SERIAL PRIMARY KEY,
    device_uid TEXT REFERENCES devices (uid),
    status     SMALLINT    NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
