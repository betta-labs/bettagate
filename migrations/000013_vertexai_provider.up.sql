-- +goose Up
-- Allow the Vertex AI native adapter provider type.

ALTER TABLE providers DROP CONSTRAINT IF EXISTS providers_type_check;
ALTER TABLE providers
    ADD CONSTRAINT providers_type_check
    CHECK (type IN (
        'openai', 'anthropic', 'gemini', 'openai-compatible',
        'deepseek', 'kimi', 'zhipu', 'qwen', 'azure', 'bedrock',
        'qianfan', 'bailian', 'volcengine',
        'mistral', 'cohere', 'ollama', 'yi', 'baichuan', 'hunyuan',
        'vertexai'
    ));
