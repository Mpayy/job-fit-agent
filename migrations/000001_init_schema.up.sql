CREATE TABLE IF NOT EXISTS jobs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    linkedin_job_id TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    company TEXT NOT NULL,
    location TEXT,
    url TEXT NOT NULL,
    source_email_id TEXT NOT NULL,
    email_received_at TIMESTAMPTZ NOT NULL,
    filtered_reason TEXT CHECK (filtered_reason IN ('senior')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_jobs_created_at_desc ON jobs (created_at DESC);

CREATE TABLE IF NOT EXISTS jd_extractions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    jd_text TEXT NOT NULL,
    min_experience_months INTEGER CHECK (min_experience_months >= 0),
    primary_language TEXT,
    min_education TEXT CHECK (min_education IN ('sma_smk', 'd1', 'd2', 'd3', 'd4', 's1', 's2', 's3')),
    requires_active_student BOOLEAN NOT NULL DEFAULT false,
    summary TEXT NOT NULL,
    model TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_jd_extractions_job_id_created_at_desc ON jd_extractions (job_id, created_at DESC);
