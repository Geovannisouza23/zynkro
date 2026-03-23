# Zynkro Tech SaaS Platform

Full-stack SaaS web app for Irish SMEs transitioning from spreadsheets and manual workflows to automation.

## Stack

- Frontend: Next.js App Router, React, TypeScript, Tailwind CSS
- Backend: Golang (Gin), PostgreSQL, JWT authentication
- DevOps: Docker, docker-compose, environment-based configuration

## Implemented Features

- Marketing website with SaaS funnel sections (hero, problem, solutions, benefits, use cases, pricing, about, contact)
- Lead capture form from marketing page persisted to PostgreSQL
- JWT authentication (register/login)
- Post-registration email automation flow (console sender factory)
- Protected dashboard API + dashboard UI with insights and module previews
- Go backend using clean architecture layers and dependency injection

## Project Structure

- `frontend/` Next.js client app
- `backend/` Go API with clean architecture (`internal/domain`, `internal/application`, `internal/infrastructure`, `internal/interfaces`)
- `docker-compose.yml` local orchestration

## Run With Docker

```bash
docker compose up --build
```

Services:

- Frontend: http://localhost:3000
- Backend: http://localhost:8080
- PostgreSQL: localhost:5432

## Run Locally Without Docker

### Backend

```bash
cd backend
cp .env.example .env
go run ./cmd/api
```

### Frontend

```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

## Main API Endpoints

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/leads`
- `GET /api/v1/dashboard/insights` (JWT protected)

## Deployment Targets

- Frontend: Vercel
- Backend + PostgreSQL: VPS or cloud container host
