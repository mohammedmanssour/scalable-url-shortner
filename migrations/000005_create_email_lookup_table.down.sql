-- Drop email_lookup table and indexes
DROP INDEX IF EXISTS idx_email_lookup_shard_id;
DROP INDEX IF EXISTS idx_email_lookup_user_id;
DROP INDEX IF EXISTS idx_email_lookup_email;
DROP TABLE IF EXISTS public.email_lookup;