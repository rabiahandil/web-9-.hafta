# CampusConnect — NestJS Servisi

CampusConnect'in ana backend servisi: kullanıcılar, kimlik doğrulama (JWT) ve etkinlik yönetimi için REST + GraphQL API.

Projenin tamamı, mimari ve API listesi için ana dizindeki [README](../README.md) dosyasına bakın.

## Klasörler

```
src/
├── auth/      # JWT ile giriş ve yetkilendirme
├── users/     # Kullanıcı işlemleri
├── events/    # Etkinlik işlemleri
├── prisma/    # Veritabanı bağlantısı
└── common/    # Ortak yardımcılar
```

## Çalıştırma

```bash
npm install
cp .env.example .env   # Değerleri düzenle
npx prisma migrate dev
npm run start:dev
```

Testler: `npm test`
