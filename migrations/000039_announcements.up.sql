CREATE TABLE announcements (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 author_id uuid NOT NULL REFERENCES users,
 division text REFERENCES divisions(code),
 title text NOT NULL CHECK(length(trim(title)) BETWEEN 1 AND 100),
 body text NOT NULL CHECK(length(trim(body)) BETWEEN 1 AND 500),
 publish_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL DEFAULT now() + interval '7 days',
 CHECK(expires_at > publish_at)
);
