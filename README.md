# AnketApp

Twitter benzeri sosyal medya uygulaması - anketler ve sosyal etkileşim odaklı.

## Proje Yapısı

```
AnketApp/
├── backend/      # Go backend API
├── frontend/     # Web uygulaması (gelecek)
└── README.md
```

## Backend Setup

### Gereksinimler

1. PostgreSQL veritabanı (kullanıcı: postgres, şifre: 1234)
2. Go 1.21+

### Kurulum ve Çalıştırma

```bash
# Backend klasörüne git
cd backend

# Bağımlılıkları indir
make deps

# Swagger dökümanlarını oluştur
make swagger

# Uygulamayı çalıştır
make run
```

## API Endpoints

- `POST /api/v1/auth/login` - Kullanıcı girişi (sadece username ile)

## Swagger UI Kullanımı

1. Backend'i çalıştırın: `cd backend && make run`
2. Tarayıcınızda şu adresi açın: **http://localhost:8080/swagger/index.html**
3. Swagger UI'da tüm API endpoint'lerini görebilir ve test edebilirsiniz

### Swagger'da API Test Etme

1. Swagger UI açıldığında `/api/v1/auth/login` endpoint'ini göreceksiniz
2. "Try it out" butonuna tıklayın
3. Request body'ye kullanıcı adını girin:
   ```json
   {
     "username": "testuser"
   }
   ```
4. "Execute" butonuna tıklayın
5. Response'u görebilirsiniz

## Depolama Seçenekleri

### Yerel Depolama (Varsayılan)
Uygulamanın varsayılan ayarı yerel depolamadır. Yüklenen dosyalar `backend/uploads/` dizinine kaydedilir.

### Supabase Depolama (Opsiyonel)
Supabase'i kullanmak için:

1. Supabase hesabı oluşturun ve yeni bir proje başlatın
2. Storage bölümünden `anketapp-images` adında bir bucket oluşturun
3. Bucket'ı public yapın (Settings > Public)
4. Backend `.env` dosyasındaki Supabase ayarlarını doldurun:
   ```env
   SUPABASE_URL=https://your-project.supabase.co
   SUPABASE_API_KEY=your-supabase-api-key
   SUPABASE_BUCKET_NAME=anketapp-images
   ```

Supabase kullandığınızda tüm resimler otomatik olarak Supabase Storage'a yüklenecek ve CDN üzerinden sunulacaktır.