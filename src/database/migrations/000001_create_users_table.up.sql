CREATE TABLE
    users (
        id uuid PRIMARY KEY,
        name text,
        role text NOT NULL CHECK (role IN ('user', 'admin')) DEFAULT 'user',
        password_hash text,
        email text UNIQUE,
        phone text UNIQUE,
        created_at timestamptz NOT NULL DEFAULT now (),
        updated_at timestamptz NOT NULL DEFAULT now (),
        verified_at timestamptz NULL
    );

CREATE INDEX users_email_idx ON users (email);