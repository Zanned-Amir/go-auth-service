# go-auth-service

**Standalone authentication microservice built with Go and Gin, featuring JWT, OAuth, 2FA, refresh tokens, role‑based access control (RBAC), email verification, and password reset.**

This service is designed to be a full auth API you can run separately, or use as a foundation for other Go projects.

---

## 🚀 Features

- ✅ Register and login (email/password)
- ✅ JWT access tokens (stateless, short‑lived)
- ✅ Refresh tokens with rotation (long‑lived, stored in DB)
- ✅ Role‑based access control (RBAC) using `ADMIN`, `USER`, etc.
- ✅ Email verification (verify on signup)
- ✅ Password reset / forgot password
- ✅ 2FA / TOTP (two‑factor authentication)
- ✅ OAuth2 login (Google, GitHub, etc.)
- ✅ Rate limiting for login and auth endpoints
- ✅ PostgreSQL + migrations via `golang‑migrate`
- ✅ Structured by modules: `internal/user`, `internal/mailer`, `internal/middleware`
- ✅ Configurable via `.env` + `godotenv`
- ✅ Graceful shutdown with signal handling

---

## ⚙️ Tech Stack

- **Language**: Go 1.22+
- **Framework**: [Gin](https://gin-gonic.com)
- **Database**: PostgreSQL
- **Database tools**: `pgx`, `sqlc`, `sqlx`
- **Migrations**: `golang‑migrate`
- **Mail**: `go‑mail` (SMTP)
- **Auth**: JWT, 2FA, OAuth2 (`golang.org/x/oauth2`)
- **Dependencies**: `github.com/joho/godotenv`, `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `golang.org/x/oauth2`
- **Local dev**: `docker` / `docker-compose` for PostgreSQL

---
