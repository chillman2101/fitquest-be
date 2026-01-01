# Fitness Backend API

Backend API untuk aplikasi fitness tracker menggunakan Go, Gin Framework, GORM, PostgreSQL, dan JWT authentication.

## Tech Stack

- **Go** - Programming language
- **Gin** - HTTP web framework
- **GORM** - ORM library
- **PostgreSQL** - Database
- **JWT** - Authentication
- **bcrypt** - Password hashing

## Project Structure

```
be-fitness/
├── config/          # Configuration files
│   ├── database.go  # Database connection
│   └── env.go       # Environment variables
├── controllers/     # Request handlers
│   ├── auth.go      # Authentication controller
│   ├── user.go      # User controller
│   └── workout.go   # Workout controller
├── middleware/      # Middleware functions
│   ├── auth.go      # JWT authentication middleware
│   └── cors.go      # CORS middleware
├── models/          # Database models
│   ├── user.go      # User model
│   ├── workout.go   # Workout models
│   └── migrate.go   # Migration helper
├── routes/          # Route definitions
│   └── routes.go    # API routes
├── utils/           # Utility functions
│   ├── jwt.go       # JWT utilities
│   └── response.go  # Response helpers
├── .env             # Environment variables (create from .env.example)
├── .env.example     # Example environment variables
├── go.mod           # Go module dependencies
└── main.go          # Application entry point
```

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher

### Installation

1. Clone repository dan masuk ke direktori backend:
```bash
cd be-fitness
```

2. Install dependencies:
```bash
go mod download
```

3. Setup PostgreSQL database:
```sql
CREATE DATABASE fitness_db;
```

4. Copy `.env.example` ke `.env` dan sesuaikan konfigurasi:
```bash
cp .env.example .env
```

Edit file `.env`:
```env
PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=fitness_db

JWT_SECRET=your_secret_key_here
```

5. Run aplikasi:
```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`

## API Endpoints

### Health Check
- `GET /health` - Check API status

### Authentication
- `POST /api/v1/auth/register` - Register user baru
- `POST /api/v1/auth/login` - Login user

### User (Protected)
- `GET /api/v1/user/profile` - Get user profile
- `PUT /api/v1/user/profile` - Update user profile
- `DELETE /api/v1/user/account` - Delete user account

### Exercises (Protected)
- `GET /api/v1/exercises` - Get all exercises
- `GET /api/v1/exercises/:id` - Get exercise by ID

### Workout Plans (Protected)
- `GET /api/v1/workout-plans` - Get user's workout plans
- `POST /api/v1/workout-plans` - Create workout plan

### Workout Logs (Protected)
- `GET /api/v1/workout-logs` - Get user's workout logs
- `POST /api/v1/workout-logs` - Create workout log

## API Examples

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Get Profile (Protected)
```bash
curl -X GET http://localhost:8080/api/v1/user/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Update Profile (Protected)
```bash
curl -X PUT http://localhost:8080/api/v1/user/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "age": 25,
    "gender": "male",
    "height": 175,
    "weight": 70,
    "fitness_goal": "lose_weight",
    "activity_level": "moderate"
  }'
```

## Database Models

### User
- ID, Email, Password (hashed), Name
- Age, Gender, Height, Weight
- FitnessGoal, ActivityLevel
- Relations: WorkoutPlans, WorkoutLogs

### Exercise
- ID, Name, Description
- Category, MuscleGroup, Difficulty
- Sets, Reps, Duration, RestTime, CaloriesBurn

### WorkoutPlan
- ID, UserID, Name, Description
- DaysPerWeek, Duration
- Relations: Exercises (many-to-many)

### WorkoutLog
- ID, UserID, ExerciseID
- WorkoutDate, SetsCompleted, RepsCompleted
- Duration, CaloriesBurned, Notes

## Development

### Run in development mode:
```bash
go run main.go
```

### Build for production:
```bash
go build -o fitness-api
./fitness-api
```

### Run tests:
```bash
go test ./...
```

## Security Features

- Password hashing dengan bcrypt
- JWT-based authentication
- CORS middleware
- Input validation
- SQL injection protection via GORM

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8080 |
| DB_HOST | PostgreSQL host | localhost |
| DB_PORT | PostgreSQL port | 5432 |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | - |
| DB_NAME | Database name | fitness_db |
| JWT_SECRET | JWT signing key | - |
| GIN_MODE | Gin mode (debug/release) | debug |

## License

MIT
