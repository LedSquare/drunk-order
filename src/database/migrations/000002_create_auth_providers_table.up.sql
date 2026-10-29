CREATE TABLE
    auth_providers (
        id uuid PRIMARY KEY,
        user_id uuid REFERENCES users (id) ON DELETE CASCADE,
        provider text NOT NULL CHECK (provider IN ('google', 'telegram')),
        provider_user_id text,
        created_at timestamptz NOT NULL DEFAULT now (),
        updated_at timestamptz NOT NULL DEFAULT now ()
    );

CREATE INDEX auth_providers_user_id_idx ON auth_providers (user_id);