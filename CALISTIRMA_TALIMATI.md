# AnketApp Çalıştırma Talimatı

## Backend Çalıştırma

### 1. PostgreSQL Kurulumu
Backend PostgreSQL veritabanı kullanıyor. PostgreSQL'in kurulu ve çalışıyor olduğundan emin olun.

### 2. Veritabanı Ayarları
Backend `.env` dosyasındaki ayarlar:
- Veritabanı Kullanıcısı: `postgres`
- Veritabanı Şifresi: `1234`
- Veritabanı Adı: `anketapp` (otomatik oluşturulacak)

### 3. Backend'i Başlatma

```bash
# Terminal 1'de - Backend klasörüne gidin
cd backend

# Bağımlılıkları yükleyin
go mod tidy

# Backend'i çalıştırın
go run cmd/server/main.go
```

Backend başarıyla çalıştığında şu mesajı göreceksiniz:
```
Database 'anketapp' created successfully
Database connection established
Server starting on port 8080
```

## Frontend Çalıştırma

### 1. Frontend'i Başlatma

```bash
# Terminal 2'de - Frontend klasörüne gidin
cd frontend

# Bağımlılıkları yükleyin (ilk kurulumda)
npm install

# Frontend'i çalıştırın
npm start
```

Frontend otomatik olarak http://localhost:3000 adresinde açılacaktır.

## Uygulamayı Kullanma

1. Tarayıcınızda http://localhost:3000 adresini açın
2. İlk kullanımda "Kayıt Ol" butonuna tıklayarak yeni kullanıcı oluşturun
3. Sadece kullanıcı adı ile kayıt olabilirsiniz (şifre yok)
4. Giriş yaptıktan sonra:
   - Gönderi paylaşabilirsiniz
   - Gönderileri beğenebilirsiniz (❤️)
   - Retweet/Alıntı yapabilirsiniz (🔁)
   - Anket oluşturabilirsiniz (Sol menüden "Anket Oluştur")
   - Profilinize tıklayarak profil fotoğrafı ve bio ekleyebilirsiniz
   - Anketlerinizi görebilirsiniz (Sol menüden "Anketlerim")

## Önemli Notlar

- Backend'in 8080 portunda çalıştığından emin olun
- Frontend'in 3000 portunda çalıştığından emin olun
- PostgreSQL servisinin aktif olduğundan emin olun

## Sorun Giderme

### Backend başlamıyorsa:
1. PostgreSQL'in çalıştığını kontrol edin
2. 8080 portunun başka bir uygulama tarafından kullanılmadığından emin olun
3. `.env` dosyasındaki veritabanı bilgilerini kontrol edin

### Frontend başlamıyorsa:
1. `npm install` ile tüm bağımlılıkların yüklendiğinden emin olun
2. 3000 portunun boş olduğundan emin olun
3. Backend'in çalıştığından emin olun

### API hatası alıyorsanız:
1. Backend'in gerçekten çalıştığını kontrol edin
2. Frontend'deki API_BASE_URL'in doğru olduğunu kontrol edin (http://localhost:8080/api/v1)