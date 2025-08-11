# Social Media App - Backend

## Swagger UI Nasıl Açılır?

### 1. Terminal'de Backend'i Çalıştırın:

**Normal çalıştırma:**
```bash
make run
# veya
go run cmd/server/main.go
```

**Development mode (otomatik yeniden başlatma):**
```bash
make dev
# Air ile kod değişikliklerinde otomatik restart
```

### 2. Backend Çalıştığında Göreceğiniz Çıktı:
```
2025/07/06 16:42:33 Database 'social_media_db' already exists
2025/07/06 16:42:33 Database connection established
2025/07/06 16:42:33 Server starting on port 8080
[GIN-debug] Listening and serving HTTP on :8080
```

### 3. Tarayıcınızı Açın ve Şu Adrese Gidin:
```
http://localhost:8080/swagger/index.html
```

### 4. Swagger UI Görünümü:
- Tüm API endpoint'lerini listeleyecek
- Her endpoint'in detaylarını görebilirsiniz
- "Try it out" butonu ile API'yi test edebilirsiniz

## API Test Örneği:

1. Swagger UI'da `/api/v1/auth/login` endpoint'ini bulun
2. Üzerine tıklayarak genişletin
3. "Try it out" butonuna basın
4. Request body alanına şunu yazın:
```json
{
  "username": "denemekullanici"
}
```
5. "Execute" butonuna basın
6. Aşağıda Response bölümünde sonucu göreceksiniz

## Terminal'den Test:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "yenikullanici"}'
```