CREATE TABLE IF NOT EXISTS bugtracker.session(
    id UUID PRIMARY KEY,
    token_hash varchar(255),
    user_id UUID REFERENCES bugtracker.user(id) NOT NULL,
    expires_at TIMESTAMP NOT NULL
)