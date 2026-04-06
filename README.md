# CampusConnect

**Öğrenci:** Rabia Handil
**Okul No:** 24080410008

Üniversite etkinlik platformu — NestJS + Go polyglot backend. Öğrenci topluluklarının etkinliklerini yönetebildiği, bildirim ve istatistik altyapısıyla güçlendirilmiş bir sistemdir.

## Teknolojiler
- NestJS (TypeScript) — REST + GraphQL Ana Backend Servisi
- Go — Notification + Analytics Yardımcı Servisi
- PostgreSQL — Veritabanı
- Docker & Docker Compose — Konteynerleştirme

## Kurulum

### Gereksinimler
- Node.js 18+
- Go 1.21+
- PostgreSQL 15+
- Docker ve Docker Compose

### NestJS Service
```bash
cd nestjs-service
npm install
cp .env.example .env   # Değerleri düzenle
npx prisma migrate dev
npm run start:dev
```

### Go Service
```bash
cd go-service
go mod download
cp .env.example .env   # Değerleri düzenle
go run main.go
```

### Docker Compose İle Çalıştırma
```bash
docker-compose up -d
```
Tüm servisler yaklaşık 30 saniye içinde ayağa kalkacaktır.

## Environment Variables
- `DATABASE_URL`: PostgreSQL bağlantı dizesi
- `JWT_SECRET`: NestJS yetkilendirmesi için anahtar
- `API_KEY`: Go servisine istek atarken kullanılacak API Key
- `GO_WEBHOOK_URL`: NestJS'ten Go servisine gönderilecek Webhook URL'i
- `WEBHOOK_SECRET`: HMAC doğrulama için Webhook Secret

## API Endpoints

### NestJS (REST) - Port 3000
| Metot  | Path | Açıklama |
|--------|------|----------|
| POST   | `/api/v1/users` | Kullanıcı oluştur |
| GET    | `/api/v1/users` | Kullanıcı listesi |
| GET    | `/api/v1/users/:id` | Tekil kullanıcı |
| PATCH  | `/api/v1/users/:id` | Kullanıcı güncelle |
| DELETE | `/api/v1/users/:id` | Kullanıcı sil |
| POST   | `/api/v1/events` | Etkinlik oluştur (JWT Korumalı) |
| GET    | `/api/v1/events` | Etkinlik listesi (Pagination & Filter) |
| GET    | `/api/v1/events/:id` | Tekil etkinlik |
| PATCH  | `/api/v1/events/:id` | Etkinlik güncelle |
| DELETE | `/api/v1/events/:id` | Etkinlik sil (JWT Korumalı) |
| POST   | `/api/v1/auth/register` | Kayıt ol |
| POST   | `/api/v1/auth/login` | Giriş yap & JWT al |

### NestJS (GraphQL) - /graphql
- `query events`
- `query event(id)`
- `query myEvents`
- `mutation joinEvent`
- `mutation leaveEvent`
- `mutation createUser`

### Go Service (REST & Webhook) - Port 8080
| Metot  | Path | Açıklama |
|--------|------|----------|
| POST   | `/api/v1/webhooks/events` | NestJS'ten gelen webhook'u dinler |
| GET    | `/api/v1/notifications` | Son bildirimleri listeler (API Key Korumalı) |
| GET    | `/api/v1/analytics/popular` | En çok katılımlı 5 etkinlik (API Key Korumalı) |
| GET    | `/api/v1/analytics/categories` | Kategori bazlı etkinlikler (API Key Korumalı) |
| GET    | `/api/v1/analytics/weekly` | Son 7 günlük grafik verisi (API Key Korumalı) |

## Örnek Kullanım

```bash
# Register
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali","email":"ali@mail.com","password":"123456"}'

# Get Analytics
curl -X GET http://localhost:8080/api/v1/analytics/popular \
  -H "X-API-Key: test-api-key-change-me"
```

## Mimari Kararlar
- **NestJS + Go Polyglot Yaklaşımı:** Kompleks iş kuralları ve GraphQL sorguları için NestJS kullanılırken, asenkron bildirimler ve istatistik işlemlerini hızlı ve izole biçimde yürütebilmek adına Go tercih edilmiştir.
- **Webhook İletişimi:** İki servis arasında bağımlılığı en aza indirmek ve olay güdümlü bir yapı kurmak için Webhook kullanılmıştır. Güvenlik için HMAC SHA256 (X-Webhook-Signature) imzası bulunmaktadır.
- **Rate Limiting (Token Bucket):** Go servisindeki API'leri korumak amacıyla IP bazlı saniyede 60 istek için rate limiting middleware eklenmiştir.
- **N+1 Sorgu Engelleme:** GraphQL tarafında iç içe sorguların performans kaybına neden olmaması için Prisma'nın include mekanizması (veya DataLoader) kullanılmıştır.
