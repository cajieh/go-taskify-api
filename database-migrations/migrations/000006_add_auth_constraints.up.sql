ALTER TABLE users ADD CONSTRAINT users_username_key UNIQUE (username);
ALTER TABLE tokens ADD CONSTRAINT tokens_refresh_token_key UNIQUE (refresh_token);
