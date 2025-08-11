# Supabase Storage Kurulum Rehberi

## 1. Supabase Hesabı Oluşturma

1. [https://supabase.com](https://supabase.com) adresine gidin
2. "Start your project" butonuna tıklayın
3. GitHub ile giriş yapın veya email ile kayıt olun

## 2. Yeni Proje Oluşturma

1. Dashboard'da "New Project" butonuna tıklayın
2. Proje bilgilerini girin:
   - Project name: AnketApp (veya istediğiniz isim)
   - Database Password: Güçlü bir şifre belirleyin
   - Region: Size en yakın bölgeyi seçin (örn: Frankfurt)
3. "Create new project" butonuna tıklayın

## 3. Storage Bucket Oluşturma

1. Sol menüden "Storage" sekmesine gidin
2. "Create a new bucket" butonuna tıklayın
3. Bucket ayarları:
   - Name: `anketapp-images`
   - Public bucket: ✓ (işaretleyin - resimler herkese açık olacak)
4. "Create bucket" butonuna tıklayın

## 4. API Anahtarlarını Alma

1. Sol menüden "Settings" → "API" sekmesine gidin
2. Şu bilgileri kopyalayın:
   - Project URL: `https://xxxxx.supabase.co`
   - Anon/Public key: `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...`

## 5. Backend .env Dosyasını Güncelleme

`.env` dosyasında şu satırları güncelleyin:

```env
# Supabase Storage Configuration
SUPABASE_URL=https://your-project-id.supabase.co
SUPABASE_API_KEY=your-anon-public-key
SUPABASE_BUCKET_NAME=anketapp-images
```

## 6. Bucket Politikalarını Ayarlama (Opsiyonel)

Eğer daha güvenli bir yapı istiyorsanız, Storage policies ekleyebilirsiniz:

1. Storage → Policies sekmesine gidin
2. "anketapp-images" bucket'ı için yeni policy ekleyin
3. Örnek politikalar:
   - INSERT: Authenticated users only
   - SELECT: Public access
   - DELETE: Owner only

## Test Etme

Backend'i yeniden başlattıktan sonra, konsol loglarında:
"Using Supabase storage for upload" mesajını görmelisiniz.

## Sorun Giderme

1. CORS Hatası alırsanız:
   - Supabase Dashboard → Settings → API
   - CORS ayarlarına frontend URL'inizi ekleyin (http://localhost:3000)

2. 401 Unauthorized hatası:
   - API anahtarının doğru olduğundan emin olun
   - Bucket'ın public olduğundan emin olun

3. Bucket bulunamadı hatası:
   - Bucket isminin tam olarak "anketapp-images" olduğundan emin olun