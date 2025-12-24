# 📄 Large Scale PDF Report Generator

A fullstack boilerplate for generating large-scale PDF reports from transaction data. This project demonstrates a production-ready architecture with queue-based job processing.

![Tech Stack](https://img.shields.io/badge/Frontend-React%20%2B%20TypeScript-blue)
![Tech Stack](https://img.shields.io/badge/Backend-Golang%20%2B%20Gin-00ADD8)
![Tech Stack](https://img.shields.io/badge/Database-PostgreSQL-336791)
![Tech Stack](https://img.shields.io/badge/Queue-RabbitMQ-FF6600)
![Tech Stack](https://img.shields.io/badge/Infrastructure-Docker%20Compose-2496ED)

## 🏗️ Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Frontend  │────▶│  Backend    │────▶│  RabbitMQ   │
│  (React)    │     │  API (Gin)  │     │   Queue     │
└─────────────┘     └──────┬──────┘     └──────┬──────┘
                          │                    │
                          ▼                    ▼
                   ┌─────────────┐     ┌─────────────┐
                   │  PostgreSQL │◀────│   Worker    │
                   │  Database   │     │ (Consumer)  │
                   └─────────────┘     └──────┬──────┘
                                              │
                                              ▼
                                       ┌─────────────┐
                                       │   Shared    │
                                       │   Volume    │
                                       │  (uploads)  │
                                       └─────────────┘
```

## 📂 Project Structure

```
pdf-generator/
├── docker-compose.yml
├── README.md
├── uploads/                    # Shared volume for PDFs
├── frontend/
│   ├── Dockerfile
│   ├── package.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   └── src/
│       ├── App.tsx
│       ├── api/jobs.ts
│       ├── components/JobList.tsx
│       └── types/index.ts
└── backend/
    ├── Dockerfile.api
    ├── Dockerfile.worker
    ├── Dockerfile.seeder
    ├── go.mod
    ├── cmd/
    │   ├── api/main.go         # HTTP Server
    │   ├── worker/main.go      # Queue Consumer
    │   └── seeder/main.go      # Data Seeder
    └── internal/
        ├── config/config.go
        ├── database/database.go
        ├── models/models.go
        ├── queue/rabbitmq.go
        └── pdf/generator.go
```

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Git

### Step 1: Clone & Navigate

```bash
cd /path/to/pdf-generator
```

### Step 2: Start All Services

```bash
docker-compose up -d --build
```

This will start:
- PostgreSQL (port 5432)
- RabbitMQ (ports 5672, 15672)
- Backend API (port 8080)
- Backend Worker
- Frontend (port 5173)

Wait for all services to be healthy (~30-60 seconds for first build).

### Step 3: Run the Data Seeder ⚠️ IMPORTANT

The seeder will populate the database with **200,000 dummy transactions**. This is required for the PDF generator to have data.

```bash
docker-compose run --rm seeder
```

> **Note:** The seeder uses batch insert (1000 records/batch) for optimal performance. It should complete in about 30-60 seconds.

Expected output:
```
=== Transaction Data Seeder ===
Target: 200000 records with batch size of 1000
Database connected successfully
Running database migrations...
Migrations completed successfully
Progress: 5.0% (10/200 batches)
Progress: 10.0% (20/200 batches)
...
=== Seeding Completed ===
Total records inserted: 200000
Time elapsed: 45.123s
Speed: 4432 records/second
```

### Step 4: Access the Application

Open your browser and navigate to the URLs below.

## 🌐 Service URLs & Credentials

| Service | URL | Credentials |
|---------|-----|-------------|
| **Frontend** | http://localhost:5173 | - |
| **Backend API** | http://localhost:8080 | - |
| **RabbitMQ Management** | http://localhost:15672 | `guest` / `guest` |
| **PostgreSQL** | localhost:5432 | `postgres` / `postgres` |

## 📖 How to Use

1. **Open Frontend** at http://localhost:5173
2. **Check Stats** - You should see "200,000 Transactions" in the stats card
3. **Click "Generate Report"** - Creates a new export job
4. **Wait for Processing** - The job status will change: PENDING → PROCESSING → COMPLETED
5. **Download PDF** - Click the green "Download PDF" button when ready

## 🔧 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/health` | Health check |
| GET | `/api/jobs` | List all export jobs |
| GET | `/api/jobs/:id` | Get single job status |
| POST | `/api/jobs` | Create new export job |
| GET | `/api/stats` | Get transaction & job counts |
| GET | `/uploads/*` | Download PDF files (static) |

### Example API Usage

```bash
# Check health
curl http://localhost:8080/api/health

# Get stats
curl http://localhost:8080/api/stats

# Create a new export job
curl -X POST http://localhost:8080/api/jobs

# List all jobs
curl http://localhost:8080/api/jobs
```

## 🐰 RabbitMQ Dashboard

Access the RabbitMQ Management UI at http://localhost:15672

- **Username:** `guest`
- **Password:** `guest`

You can monitor:
- Queue `pdf_export` - Messages in queue
- Consumer connections
- Message rates

## 🗄️ Database Schema

### Transactions Table

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| transaction_date | TIMESTAMP | Date of transaction |
| amount | DECIMAL(15,2) | Transaction amount |
| description | TEXT | Transaction description |
| category | VARCHAR(50) | Category (Salary, Food, etc.) |
| status | VARCHAR(20) | Completed/Pending/Failed |
| created_at | TIMESTAMP | Record creation time |

### Export Jobs Table

| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| status | VARCHAR(20) | PENDING/PROCESSING/COMPLETED/FAILED |
| file_url | VARCHAR(255) | Path to generated PDF |
| message | TEXT | Error message (if failed) |
| created_at | TIMESTAMP | Job creation time |
| updated_at | TIMESTAMP | Last update time |

## 🛠️ Development Commands

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend-api
docker-compose logs -f backend-worker
docker-compose logs -f frontend
```

### Restart Services

```bash
# Restart all
docker-compose restart

# Restart specific service
docker-compose restart backend-api
```

### Stop Everything

```bash
docker-compose down
```

### Stop & Remove Volumes (Reset Database)

```bash
docker-compose down -v
```

### Rebuild After Code Changes

```bash
docker-compose up -d --build backend-api backend-worker
```

## 📊 Performance Notes

- **Seeder:** Uses batch insert (1000 records/batch) for ~4000 records/second
- **PDF Generation:** Limited to 10,000 transactions per PDF for performance
- **Worker:** Uses fair dispatch (prefetch=1) for reliable processing

## 🔒 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | postgres | Database host |
| DB_PORT | 5432 | Database port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | postgres | Database password |
| DB_NAME | pdf_generator | Database name |
| RABBITMQ_URL | amqp://guest:guest@rabbitmq:5672/ | RabbitMQ connection |
| UPLOAD_PATH | /app/uploads | Path for PDF storage |
| VITE_API_URL | http://localhost:8080 | Backend API URL |

## 🐛 Troubleshooting

### "Failed to connect to server"

Make sure all services are running:
```bash
docker-compose ps
```

### "0 Transactions" in Stats

Run the seeder:
```bash
docker-compose run --rm seeder
```

### PDF Not Generating

Check worker logs:
```bash
docker-compose logs -f backend-worker
```

### Port Already in Use

Stop conflicting services or change ports in `docker-compose.yml`.

## 📝 License

MIT License - Feel free to use this boilerplate for your projects!
