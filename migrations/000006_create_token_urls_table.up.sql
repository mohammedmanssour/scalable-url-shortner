-- Create token_urls table for storing shortened URLs
CREATE TABLE IF NOT EXISTS token_urls (
    id BIGINT PRIMARY KEY DEFAULT insta5.next_id(),
    user_id BIGINT NOT NULL,
    original_url TEXT NOT NULL,
    hash VARCHAR(255) NOT NULL,
    click_count BIGINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_token_urls_user_id ON token_urls(user_id);