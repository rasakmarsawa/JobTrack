CREATE TABLE IF NOT EXISTS job_applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name VARCHAR NOT NULL,
    job_title VARCHAR NOT NULL,
    job_url TEXT,
    platform VARCHAR,
    work_mode VARCHAR,
    location VARCHAR,
    salary_min BIGINT,
    salary_max BIGINT,
    status VARCHAR NOT NULL,
    applied_date DATE,
    resume_url TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_job_applications_user_status_date
    ON job_applications(user_id, status, applied_date);
