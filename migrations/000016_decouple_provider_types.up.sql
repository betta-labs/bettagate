-- +goose Up
-- Decouple provider types by dropping the hardcoded CHECK constraint on providers.type,
-- allowing operators to register any custom OpenAI-compatible provider string (e.g. groq, together, siliconflow).

ALTER TABLE providers DROP CONSTRAINT IF EXISTS providers_type_check;
