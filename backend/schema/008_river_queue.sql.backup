-- River queue tables for background job processing
-- This will create the necessary tables for River queue system

-- Enable the pgcrypto extension for UUID generation
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- River job tables (these are created by River migrations, but we'll add them manually)
CREATE TABLE IF NOT EXISTS river_job (
    id bigserial PRIMARY KEY,
    args jsonb NOT NULL,
    attempt smallint NOT NULL DEFAULT 0,
    attempted_at timestamptz,
    attempted_by text[],
    created_at timestamptz NOT NULL DEFAULT now(),
    errors jsonb[],
    finalized_at timestamptz,
    kind text NOT NULL,
    max_attempts smallint NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}',
    priority smallint NOT NULL DEFAULT 1,
    queue text NOT NULL DEFAULT 'default',
    scheduled_at timestamptz NOT NULL DEFAULT now(),
    state text NOT NULL DEFAULT 'available',
    tags text[],
    unique_key bytea,
    CONSTRAINT river_job_args_check CHECK (jsonb_typeof(args) = 'object'),
    CONSTRAINT river_job_kind_length CHECK (char_length(kind) > 0 AND char_length(kind) < 128),
    CONSTRAINT river_job_max_attempts_check CHECK (max_attempts >= 1 AND max_attempts <= 25),
    CONSTRAINT river_job_metadata_check CHECK (jsonb_typeof(metadata) = 'object'),
    CONSTRAINT river_job_priority_check CHECK (priority >= 1 AND priority <= 4),
    CONSTRAINT river_job_queue_length CHECK (char_length(queue) > 0 AND char_length(queue) < 128),
    CONSTRAINT river_job_state_check CHECK (state IN ('available', 'cancelled', 'completed', 'discarded', 'pending', 'retryable', 'running', 'scheduled'))
);

CREATE INDEX IF NOT EXISTS river_job_args_index ON river_job USING gin (args);
CREATE INDEX IF NOT EXISTS river_job_kind_index ON river_job (kind);
CREATE INDEX IF NOT EXISTS river_job_metadata_index ON river_job USING gin (metadata);
CREATE INDEX IF NOT EXISTS river_job_priority_index ON river_job (priority);
CREATE INDEX IF NOT EXISTS river_job_queue_index ON river_job (queue);
CREATE INDEX IF NOT EXISTS river_job_state_index ON river_job (state);
CREATE INDEX IF NOT EXISTS river_job_unique_key_index ON river_job (unique_key);

-- Compound indexes for job fetching
CREATE INDEX IF NOT EXISTS river_job_state_queue_priority_id_index ON river_job (state, queue, priority, id) WHERE state IN ('available', 'retryable');
CREATE INDEX IF NOT EXISTS river_job_scheduled_at_index ON river_job (scheduled_at) WHERE state = 'scheduled';

-- River leadership table
CREATE TABLE IF NOT EXISTS river_leader (
    elected_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    leader_id text NOT NULL,
    name text PRIMARY KEY,
    CONSTRAINT river_leader_name_length CHECK (char_length(name) > 0 AND char_length(name) < 128)
);

-- River migration table
CREATE TABLE IF NOT EXISTS river_migration (
    id bigserial PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now(),
    version bigint NOT NULL UNIQUE
);

-- Insert initial migration version
INSERT INTO river_migration (version) VALUES (1) ON CONFLICT (version) DO NOTHING;

-- Comments for documentation
COMMENT ON TABLE river_job IS 'River queue jobs table for background processing';
COMMENT ON TABLE river_leader IS 'River queue leadership coordination';
COMMENT ON TABLE river_migration IS 'River queue migration tracking';
