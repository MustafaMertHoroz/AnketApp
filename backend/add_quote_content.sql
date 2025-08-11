-- Add quote_content column to posts table if it doesn't exist
ALTER TABLE posts ADD COLUMN IF NOT EXISTS quote_content TEXT;

-- Update existing retweets to have empty quote_content if null
UPDATE posts SET quote_content = '' WHERE quote_content IS NULL AND original_post_id IS NOT NULL;