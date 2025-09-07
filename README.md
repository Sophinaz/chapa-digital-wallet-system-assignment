## Chapa Digital Wallet System

A Go (Gin) backend for a simple digital wallet system with authentication, wallets, and transactions. Uses PostgreSQL via GORM, JWT for auth, and Docker for local development.

### Tech stack
- **Language**: Go 1.23 (toolchain 1.24)
- **Web**: Gin
- **ORM**: GORM (PostgreSQL driver)
- **Auth**: JWT
- **Config**: dotenv
- **Infra**: Docker, docker compose, migrate/migrate

### Project structure
```
cmd/
  handlers/           
    authHandler.go
    transactionHandler.go
    wallethandler.go
  routers/            
    authRoute.go
    route.go
    transactionRoute.go
    walletRoute.go
  main.go             

infrastructure/
  db/db.go            
  hash/hash.go        
  jwt/jwt.go          

internal/
  configs/config.go   
  dtos/               
  errors/error.go     
  middlewares/auth.go 
  models/             
  repositories/       
  services/           

migrations/
  000001_init_migration.up.sql   
  000001_init_migration.down.sql 

Dockerfile
docker-compose.yml
go.mod / go.sum
.env (your local config - not committed)
```

### Instructions to run the project

### Sample .env
Create a `.env` file in the project root. Example:
```
SERVER_HOST=localhost
SERVER_PORT=8080
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=12345678
DATABASE_NAME=chapa
JWT_SECRET_KEY=very_secure
JWT_EXPIRY_TIME=3600
```


### To run the project

1) Create `.env` as above.
2) Start everything:
```
docker compose up --build
```
This brings up:
- postgres (with healthcheck)
- migrate (applies `migrations/*.sql` once)
- backend (exposes port 8080)

API will be available at:
```
http://localhost:8080/api/v1
```

Shutdown:
```
docker compose down
```
