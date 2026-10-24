CREATE TABLE
    users (
        id uuid PRIMARY KEY,
        name text NOT NULL,
        role text NOT NULL,
        password_hash text,
        email text UNIQUE,
        phone text UNIQUE,
        created_at timestamptz NOT NULL DEFAULT now (),
        updated_at timestamptz NOT NULL DEFAULT now ()
    )