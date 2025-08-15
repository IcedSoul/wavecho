# WaveEcho

A modern full-stack web application built with Go and Next.js.

## Tech Stack

### Backend
- **Go 1.21+** - Programming language
- **Fiber** - Web framework
- **GORM** - ORM for database operations
- **MySQL** - Primary database
- **Redis** - Caching and session storage
- **JWT** - Authentication
- **Zap** - Structured logging

### Frontend
- **Next.js 15** - React framework with App Router
- **TypeScript** - Type safety
- **Tailwind CSS** - Styling
- **Radix UI** - Component library
- **Zustand** - State management
- **React Hook Form** - Form handling
- **Zod** - Schema validation
- **Axios** - HTTP client

### DevOps
- **Docker** - Containerization
- **Docker Compose** - Multi-container orchestration

## Project Structure

```
wavecho/
├── server/                 # Backend Go application
│   ├── cmd/               # Application entrypoints
│   ├── internal/          # Private application code
│   │   ├── config/        # Configuration management
│   │   ├── handlers/      # HTTP handlers
│   │   ├── middleware/    # HTTP middleware
│   │   ├── models/        # Data models
│   │   ├── routes/        # Route definitions
│   │   └── utils/         # Utility functions
│   ├── pkg/              # Public packages
│   │   └── logger/        # Logging package
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── config.yaml
│   ├── .env.example
│   └── Dockerfile
├── client/                # Frontend Next.js application
│   ├── src/
│   │   ├── app/           # App Router pages
│   │   ├── components/    # React components
│   │   ├── lib/           # Utility libraries
│   │   └── store/         # State management
│   ├── public/            # Static assets
│   ├── package.json
│   ├── next.config.js
│   ├── tailwind.config.js
│   ├── tsconfig.json
│   └── Dockerfile
├── scripts/               # Database and deployment scripts
├── docker-compose.yml     # Docker services configuration
├── .env.example          # Environment variables template
└── README.md
```

## Getting Started

### Prerequisites

- **Go 1.21+**
- **Node.js 18+**
- **Docker & Docker Compose**
- **MySQL 8.0+**
- **Redis 7+**

### Development Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd wavecho
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Start services with Docker Compose**
   ```bash
   docker-compose up -d mysql redis
   ```

4. **Run the backend**
   ```bash
   cd server
   go mod download
   go run main.go
   ```

5. **Run the frontend**
   ```bash
   cd client
   npm install
   npm run dev
   ```

6. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

### Production Deployment

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up -d
   ```

2. **Access the application**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080

## API Endpoints

### Authentication
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `GET /api/auth/profile` - Get user profile
- `POST /api/auth/logout` - User logout

### Health Check
- `GET /api/health` - Service health status

## Environment Variables

### Backend (.env)
```env
# Server
ENV=development
PORT=8080
LOG_LEVEL=info

# Database
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=wavecho

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRATION=24

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

### Frontend
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Development Commands

### Backend
```bash
# Run development server
go run main.go

# Build binary
go build -o bin/server main.go

# Run tests
go test ./...

# Format code
go fmt ./...

# Lint code
golangci-lint run
```

### Frontend
```bash
# Development server
npm run dev

# Build for production
npm run build

# Start production server
npm start

# Lint code
npm run lint

# Type check
npm run type-check
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.