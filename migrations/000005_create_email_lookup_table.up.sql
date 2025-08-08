-- Create email_lookup table in public schema
-- This table stores all emails from all users across all shards for uniqueness checking
CREATE TABLE IF NOT EXISTS public.email_lookup (
    id BIGINT PRIMARY KEY DEFAULT insta5.next_id(),
    email VARCHAR(255) NOT NULL UNIQUE,
    user_id BIGINT NOT NULL,
    shard_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_email_lookup_email ON public.email_lookup(email);
CREATE INDEX IF NOT EXISTS idx_email_lookup_user_id ON public.email_lookup(user_id);
CREATE INDEX IF NOT EXISTS idx_email_lookup_shard_id ON public.email_lookup(shard_id);