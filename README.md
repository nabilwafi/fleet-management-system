<!-- @format -->

# Fleet Management System - Transjakarta

Sistem manajemen armada berbasis Go yang dapat menerima data lokasi kendaraan
melalui MQTT, menyimpan ke PostgreSQL, menyediakan REST API, dan memproses event
geofence menggunakan RabbitMQ.

## Arsitektur Sistem

### Layered Architecture

```
├── model/          # Entitas database (ORM structs)
├── dto/            # Data Transfer Objects (request & response)
├── repository/     # Akses database
├── service/        # Business logic
├── handler/        # HTTP handlers (Fiber)
├── api/            # Router dan middleware
├── helpers/        # Validasi, error handling, response formatter
├── utils/          # Fungsi umum (pagination, geofence, dll)
├── config/         # Konfigurasi aplikasi
└── scripts/        # Mock publisher dan worker
```

### Teknologi Stack

- **Backend**: Go 1.21 dengan Fiber framework
- **Database**: PostgreSQL 15
- **Message Queue**: RabbitMQ 3.12
- **MQTT Broker**: Eclipse Mosquitto 2.0
- **ORM**: GORM
- **Containerization**: Docker & Docker Compose

## Quick Start

### Prerequisites

- Docker dan Docker Compose
- Go 1.21+ (untuk development)
- Git

### 1. Clone Repository

```bash
git clone <repository-url>
cd fleet-management-system
```

### 2. Jalankan dengan Docker Compose

```bash
# Jalankan semua service
docker-compose up -d

# Atau jalankan dengan mock publisher untuk testing
docker-compose --profile testing up -d

# Atau jalankan dengan geofence worker
docker-compose --profile worker up -d

# Jalankan semua (API + Mock Publisher + Worker)
docker-compose --profile testing --profile worker up -d
```

### 3. Verifikasi Service

```bash
# Cek status semua container
docker-compose ps

# Cek health API
curl http://localhost:8080/health

# Cek logs
docker-compose logs -f fleet-api
```

## API Endpoints

### Base URL

```
http://localhost:8080
```

### Health Check

```http
GET /health
```

### Vehicle Location Endpoints

#### 1. Get Latest Location

```http
GET /api/v1/vehicles/{vehicle_id}/location
```

**Response:**

```json
{
	"success": true,
	"message": "Latest location retrieved successfully",
	"data": {
		"vehicle_id": "B1234XYZ",
		"latitude": -6.2088,
		"longitude": 106.8456,
		"timestamp": 1715003456
	}
}
```

#### 2. Get Location History

```http
GET /api/v1/vehicles/{vehicle_id}/history?start=1715000000&end=1715009999&page=1&limit=10
```

**Query Parameters:**

- `start` (required): Unix timestamp start
- `end` (required): Unix timestamp end
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10, max: 100)

**Response:**

```json
{
	"success": true,
	"message": "Location history retrieved successfully",
	"data": {
		"data": [
			{
				"vehicle_id": "B1234XYZ",
				"latitude": -6.2088,
				"longitude": 106.8456,
				"timestamp": 1715003456
			}
		],
		"pagination": {
			"page": 1,
			"limit": 10,
			"total": 25,
			"total_pages": 3
		}
	}
}
```

## Development

### Local Development Setup

1. **Install Dependencies**

```bash
go mod download
```

2. **Setup Environment**

```bash
cp .env.example .env
# Edit .env sesuai kebutuhan
```

3. **Run Services dengan Docker**

```bash
# Jalankan hanya dependencies (PostgreSQL, RabbitMQ, Mosquitto)
docker-compose up -d postgres rabbitmq mosquitto
```

4. **Run Application Locally**

```bash
# Run main application
go run main.go

# Run mock publisher (terminal terpisah)
go run scripts/mock_publisher.go

# Run geofence worker (terminal terpisah)
go run scripts/geofence_worker.go
```

### Testing

#### Manual Testing dengan cURL

1. **Test Health Check**

```bash
curl http://localhost:8080/health
```

2. **Test Latest Location**

```bash
curl http://localhost:8080/api/v1/vehicles/B1234XYZ/location
```

3. **Test Location History**

```bash
curl "http://localhost:8080/api/v1/vehicles/B1234XYZ/history?start=1700000000&end=1800000000&page=1&limit=5"
```

#### Testing dengan Mock Data

Mock publisher akan mengirim data untuk 5 kendaraan:

- `B1234XYZ` - Dekat dengan geofence center
- `B5678ABC` - Sedikit jauh dari center
- `B9012DEF` - Area berbeda
- `B3456GHI` - Lebih jauh
- `B7890JKL` - Area lain

## Monitoring

### Service URLs

- **API**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672 (guest/guest)
- **PostgreSQL**: localhost:5432
- **MQTT Broker**: localhost:1883

### Logs

```bash
# API logs
docker-compose logs -f fleet-api

# Mock publisher logs
docker-compose logs -f mock-publisher

# Geofence worker logs
docker-compose logs -f geofence-worker

# Database logs
docker-compose logs -f postgres

# RabbitMQ logs
docker-compose logs -f rabbitmq

# MQTT logs
docker-compose logs -f mosquitto
```

## Environment Variables

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=fleet_management
DB_SSLMODE=disable

# MQTT Configuration
MQTT_BROKER=tcp://localhost:1883
MQTT_CLIENT_ID=fleet-backend
MQTT_USERNAME=
MQTT_PASSWORD=

# RabbitMQ Configuration
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
RABBITMQ_EXCHANGE=fleet.events
RABBITMQ_QUEUE=geofence_alerts

# Server Configuration
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Geofence Configuration
GEOFENCE_RADIUS=50
GEOFENCE_CENTER_LAT=-6.2088
GEOFENCE_CENTER_LON=106.8456

# Rate Limiter Configuration
RATE_LIMIT_MAX=100
RATE_LIMIT_DURATION=60
```

## Troubleshooting

### Common Issues

1. **Port Already in Use**

```bash
# Cek port yang digunakan
netstat -tulpn | grep :8080

# Stop container yang conflict
docker-compose down
```

2. **Database Connection Failed**

```bash
# Cek status PostgreSQL
docker-compose logs postgres

# Restart PostgreSQL
docker-compose restart postgres
```

3. **MQTT Connection Failed**

```bash
# Cek status Mosquitto
docker-compose logs mosquitto

# Test MQTT connection
mosquitto_pub -h localhost -t test -m "hello"
```

4. **RabbitMQ Connection Failed**

```bash
# Cek status RabbitMQ
docker-compose logs rabbitmq

# Access management UI
open http://localhost:15672
```

### Reset Everything

```bash
# Stop dan remove semua container
docker-compose down -v

# Remove images
docker-compose down --rmi all

# Rebuild dan start
docker-compose up --build -d
```
