-- Disable RLS for storage.objects table for public bucket
-- Run this in Supabase SQL Editor

-- Create policy for public access to anketapp-images bucket
CREATE POLICY "Public Access" ON storage.objects 
FOR ALL 
USING (bucket_id = 'anketapp-images')
WITH CHECK (bucket_id = 'anketapp-images');

-- Or if you want to completely disable RLS for the bucket (not recommended for production)
-- ALTER TABLE storage.objects DISABLE ROW LEVEL SECURITY;