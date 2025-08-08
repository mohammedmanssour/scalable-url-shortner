-- ====================================================================
-- PHYSICAL SHARD SETUP SCRIPT
-- ====================================================================
-- This is an example script that you should run on each physical shard.
-- Update this script based on your specific needs, but keep the 
-- function and sequence definitions as they are required for the 
-- application to work properly.
--
-- IMPORTANT: Update the shard_id values below for each shard:
-- - Shard 1: SET app.shard_id = '1'
-- - Shard 2: SET app.shard_id = '2' 
-- - Shard 3: SET app.shard_id = '3'
-- etc.
-- ====================================================================

-- Create the insta5 schema for shared functions and sequences
CREATE SCHEMA IF NOT EXISTS insta5;

-- Each Schema is a logical shard.
-- Create Schemas 
CREATE SCHEMA IF NOT EXISTS shard_2;

-- Set shard ID for public schema
-- IMPORTANT: Change this value based on your specific needs
CREATE TABLE IF NOT EXISTS public.shard_config (
    key VARCHAR(50) PRIMARY KEY,
    value VARCHAR(255)
);

INSERT INTO public.shard_config (key, value) 
VALUES ('shard_id', '1') 
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value;

-- Set shard ID specifically for the shard_2 schema
-- IMPORTANT: Change this value based on your specific needs
CREATE TABLE IF NOT EXISTS shard_2.shard_config (
    key VARCHAR(50) PRIMARY KEY,
    value VARCHAR(255)
);

INSERT INTO shard_2.shard_config (key, value) 
VALUES ('shard_id', '2') 
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value;

CREATE OR REPLACE FUNCTION insta5.get_current_schema_shard_id() RETURNS int AS $$
DECLARE
    current_schema_name text;
    shard_id_val int;
BEGIN
    -- Get the current schema
    SELECT current_schema() INTO current_schema_name;
    
    -- Query the shard_config table in the current schema
    EXECUTE format('SELECT value::int FROM %I.shard_config WHERE key = $1', current_schema_name)
    INTO shard_id_val
    USING 'shard_id';
    
    IF shard_id_val IS NULL THEN
        RAISE EXCEPTION 'shard_id not found in schema %', current_schema_name;
    END IF;
    
    RETURN shard_id_val;
EXCEPTION WHEN OTHERS THEN
    RAISE EXCEPTION 'Could not get shard_id from schema %. Error: %', current_schema_name, SQLERRM;
END;
$$ LANGUAGE PLPGSQL;

-- Create sequence for ID generation (shared across all schemas)
CREATE SEQUENCE IF NOT EXISTS insta5.table_id_seq;

-- Create next_id function for generating unique IDs across shards
-- This function uses the database's shard_id setting
CREATE OR REPLACE FUNCTION insta5.next_id(OUT result bigint) AS $$
DECLARE
    our_epoch bigint := 1314220021721;
    seq_id bigint;
    now_millis bigint;
    shard_id int;
BEGIN
    -- Get the shard ID from database configuration
    SELECT insta5.get_current_schema_shard_id() INTO shard_id;
    
    -- Generate sequence number (modulo 1024 to fit in 10 bits)
    SELECT nextval('insta5.table_id_seq') % 1024 INTO seq_id;
    
    -- Get current timestamp in milliseconds
    SELECT FLOOR(EXTRACT(EPOCH FROM clock_timestamp()) * 1000) INTO now_millis;
    
    -- Combine timestamp, shard_id, and sequence into unique ID
    -- Format: [timestamp - epoch: 41 bits][shard_id: 10 bits][sequence: 10 bits]
    result := (now_millis - our_epoch) << 23;
    result := result | (shard_id << 10);
    result := result | (seq_id);
END;
$$ LANGUAGE PLPGSQL;

-- Grant necessary permissions
GRANT USAGE ON SCHEMA insta5 TO PUBLIC;
GRANT EXECUTE ON FUNCTION insta5.get_current_schema_shard_id() TO PUBLIC;
GRANT USAGE ON SEQUENCE insta5.table_id_seq TO PUBLIC;
GRANT EXECUTE ON FUNCTION insta5.next_id() TO PUBLIC;

-- Example of setting search_path to include both schemas
-- Uncomment and modify as needed for your application
-- ALTER DATABASE CURRENT SET search_path = shard_2, public, insta5;

-- ====================================================================
-- CUSTOMIZATION NOTES:
-- 
-- 1. Update schema names (shard_2) to match your naming convention
-- 2. Update shard_id values for each physical database
-- 3. Add any additional schemas, tables, or configurations needed
-- 4. Modify permissions as required for your security model
-- ====================================================================