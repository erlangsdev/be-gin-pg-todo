# be-gin-pg

Backend API menggunakan **Go**, **Gin**, dan **PostgreSQL**.



## Deskripsi

Repository ini berisi backend service berbasis Go dengan PostgreSQL. README ini menjelaskan langkah setup dependency yang **benar dan direkomendasikan** agar project dapat dijalankan dengan baik.

---

## Informasi Lingkungan

- **Go Version**: `go1.25.3`
- **OS**: Windows

---

## 1. Inisialisasi Go Module

Pastikan berada di root project:

```bash
go mod init be-gin-pg
```

---

## 2. PostgreSQL Driver (pgx v5 + pgxpool)

Driver PostgreSQL modern dan resmi.

```bash
go get github.com/jackc/pgx/v5/pgxpool
```

Digunakan untuk:
- Koneksi database PostgreSQL
- Connection pooling

---

## 3. Environment Variable (.env)

Digunakan untuk membaca file `.env`.

```bash
go get github.com/joho/godotenv
```

---

## 4. JWT (Authentication)

Library JWT versi terbaru.

```bash
go get github.com/golang-jwt/jwt/v5
```

---

## 5. Password Hashing (bcrypt)

Digunakan untuk hashing password user.

```bash
go get golang.org/x/crypto/bcrypt
```

---

## 6. Database Migration (PostgreSQL)

Install CLI migrate dengan support PostgreSQL.

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Cek instalasi:

```bash
migrate -version
```

---

## 7. Dependency Final (Ringkasan)

```bash
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/joho/godotenv
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

---

## 8. Best Practice

- Gunakan **Go Modules**
- Hindari dependency `+incompatible`
- Gunakan versi major (`/v5`) jika tersedia
- Semua dependency tercatat di `go.mod`

---
## 8. Create Migrations db
migrate create -ext sql -dir migrations -seq create_todos_api_table

## EXECUTE migratios to db
migrate -path migrations -database $env:DATABASE_URL up

##by script
.\scripts\migrate.ps1 up

📌 Dokumen ini siap dipakai sebagai **panduan setup project Go + PostgreSQL yang benar**.


STRUKTUR PATTERN FOLDER PROJECT

cmd/api = run main
internal
- config : env config
- database : db config
- handler : logic CRUD
- helper : global function reusable
- middeware : validate and auth
- model : entity 
- repository : logic query database
- routes : service endpoint url
- logs record log app
- migrations :database migration setup
- script : execute migration db
