ALTER TABLE groups
    ADD COLUMN anthropic_oauth_via_vercel BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE groups
    ADD COLUMN vercel_ai_gateway_api_key TEXT;
