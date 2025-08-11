-- Supabase SQL Editor'de çalıştırın

-- Önce mevcut politikaları temizleyelim
DELETE FROM storage.policies WHERE bucket_id = 'anketapp-images';

-- Sonra yeni public politika ekleyelim
INSERT INTO storage.policies (bucket_id, name, definition, check_expression, using_expression)
VALUES (
  'anketapp-images',
  'Public Access',
  'bucket_id = ''anketapp-images''',
  '(bucket_id = ''anketapp-images'')',
  '(bucket_id = ''anketapp-images'')'
);

-- Alternatif: Daha basit bir yol
-- Bucket'ı tamamen public yapmak için
UPDATE storage.buckets 
SET public = true 
WHERE id = 'anketapp-images';