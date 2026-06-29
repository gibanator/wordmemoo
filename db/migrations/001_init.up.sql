CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	email text NOT NULL UNIQUE,
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS entries (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	text text NOT NULL,
	translation text NOT NULL,
	example_sentence text NOT NULL DEFAULT '',
	language text NOT NULL,
	category text NOT NULL DEFAULT '',
	created_at timestamptz NOT NULL DEFAULT now(),
	updated_at timestamptz NOT NULL DEFAULT now(),
	deleted_at timestamptz
);

CREATE INDEX IF NOT EXISTS entries_user_updated_idx ON entries (user_id, updated_at);
CREATE INDEX IF NOT EXISTS entries_user_active_idx ON entries (user_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS review_state (
	entry_id uuid PRIMARY KEY REFERENCES entries(id) ON DELETE CASCADE,
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	ease_factor numeric(4,2) NOT NULL DEFAULT 2.50,
	interval_days integer NOT NULL DEFAULT 0,
	due_at timestamptz NOT NULL DEFAULT now(),
	last_reviewed_at timestamptz,
	review_count integer NOT NULL DEFAULT 0,
	updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS review_state_user_due_idx ON review_state (user_id, due_at);

CREATE TABLE IF NOT EXISTS review_events (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	entry_id uuid NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	rating text NOT NULL CHECK (rating IN ('again', 'hard', 'good', 'easy')),
	reviewed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS review_events_user_reviewed_idx ON review_events (user_id, reviewed_at);

