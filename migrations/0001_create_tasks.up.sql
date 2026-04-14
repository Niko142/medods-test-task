CREATE TABLE IF NOT EXISTS schedules (
	id BIGSERIAL PRIMARY KEY,
	type TEXT NOT NULL,
	every_n_days INT,
	day_of_month INT,
	specific_dates TIMESTAMPTZ[],
	parity TEXT,
	starts_at TIMESTAMPTZ,
	ends_at TIMESTAMPTZ,
	signature TEXT NOT NULL,	
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_schedules_signature ON schedules(signature);

CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	schedule_id BIGINT REFERENCES schedules(id) ON DELETE CASCADE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_updated_at ON tasks (schedule_id);