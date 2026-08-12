-- Migration: 000003_guardrails.up.sql

CREATE TABLE IF NOT EXISTS guardrail_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id VARCHAR(255) NOT NULL DEFAULT '*',
    name VARCHAR(255) NOT NULL,
    category VARCHAR(50) NOT NULL,        -- 'prompt_injection', 'jailbreak', 'pii', 'keyword_blacklist'
    action VARCHAR(50) NOT NULL,          -- 'block', 'log', 'sanitize'
    patterns JSONB NOT NULL DEFAULT '[]', -- Array of regex patterns or keywords
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
