-- Per-profile "API key not required" flag for local/self-hosted models that run
-- without authentication. When set, the profile is usable with an empty api_key
-- and the UI hides the key field. Existing profiles default to requiring a key.
ALTER TABLE llm_profiles ADD COLUMN IF NOT EXISTS no_api_key BOOLEAN NOT NULL DEFAULT FALSE;
