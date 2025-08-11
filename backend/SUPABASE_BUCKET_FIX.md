# Supabase Bucket Sorunu Çözümü

## Problem
Backend'de resimler yükleniyor gibi görünüyor ama Supabase'de `anketapp-images` bucket'ı yok.

## Çözüm Adımları

### 1. Supabase Dashboard'a Giriş
- https://supabase.com/dashboard/project/heqjhpbrkbrsbcrsffhy adresine gidin
- Email ve şifrenizle giriş yapın

### 2. Bucket Oluşturma
1. Sol menüden **Storage** sekmesine gidin
2. **"New bucket"** butonuna tıklayın
3. Şu ayarları girin:
   - **Name:** `anketapp-images` (tam olarak bu isim olmalı!)
   - **Public bucket:** ✅ İşaretli olmalı (ÇOK ÖNEMLİ!)
   - **File size limit:** 10MB
   - **Allowed MIME types:** `image/*`
4. **"Create bucket"** butonuna tıklayın

### 3. RLS (Row Level Security) Politikalarını Ayarlama
**ÖNEMLİ:** Bucket public olsa bile RLS politikaları gerekiyor!

#### Yöntem 1: SQL Editor ile (Önerilen)
1. Supabase Dashboard'da **SQL Editor** sekmesine gidin
2. Şu SQL komutlarını çalıştırın:

```sql
-- Önce storage.objects için RLS'i etkinleştir
ALTER TABLE storage.objects ENABLE ROW LEVEL SECURITY;

-- Public okuma izni
CREATE POLICY "Public Access" ON storage.objects
FOR SELECT USING (bucket_id = 'anketapp-images');

-- Public yazma izni (herkes yükleyebilir)
CREATE POLICY "Public Upload" ON storage.objects
FOR INSERT WITH CHECK (bucket_id = 'anketapp-images');

-- Public güncelleme izni
CREATE POLICY "Public Update" ON storage.objects
FOR UPDATE USING (bucket_id = 'anketapp-images');

-- Public silme izni (opsiyonel)
CREATE POLICY "Public Delete" ON storage.objects
FOR DELETE USING (bucket_id = 'anketapp-images');
```

#### Yöntem 2: Dashboard UI ile
1. Storage > Policies sekmesine gidin
2. "New Policy" butonuna tıklayın
3. "For full customization" seçin
4. Her bir işlem için (SELECT, INSERT, UPDATE, DELETE) ayrı policy oluşturun:
   - **Policy name:** Public [İşlem Adı]
   - **Target roles:** anon, authenticated
   - **WITH CHECK expression:** `bucket_id = 'anketapp-images'`
   - **USING expression:** `bucket_id = 'anketapp-images'`

### 4. Test
Bucket oluşturduktan sonra uygulamayı test edin:
1. Frontend'de yeni bir resim yükleyin
2. Resim artık görünmeli!

## Neden Bu Sorun Oluştu?
- Supabase Storage API, bucket yoksa hata vermeden "başarılı" response dönüyor
- Bu yüzden backend'de upload başarılı görünüyor ama aslında bucket yok
- Bucket'ı manuel olarak oluşturmak gerekiyor (güvenlik nedeniyle anon key ile otomatik oluşturulamıyor)

## Önemli Notlar
- Bucket adı tam olarak `anketapp-images` olmalı
- Bucket **mutlaka PUBLIC** olmalı
- CORS ayarları Supabase tarafından otomatik yapılıyor