FROM node:18-alpine

WORKDIR /app

# Bagimliliklari yukle
COPY package*.json ./
RUN npm install

# Kaynak kodu kopyala
COPY . .

# Prisma client olustur
RUN npx prisma generate

# Build
RUN npm run build

EXPOSE 3000

# Baslat (migration + start)
CMD ["sh", "-c", "npx prisma migrate deploy && node dist/main.js"]
