# 🚗 SpotSync – Smart Parking & EV Charging Reservation API

A centralized backend platform for busy airports and malls to manage parking zones, with a focus on safely handling high-demand reservations for limited EV charging spots under concurrent load.

**Live URL:** `https://your-app-name.onrender.com` <!-- TODO: replace with your deployed URL -->
**GitHub Repo:** `https://github.com/MahdiHDev/spotsync-api` <!-- TODO: confirm repo name -->

---

## ✨ Features

- JWT-based authentication with role-based access control (`driver`, `admin`)
- Password hashing with bcrypt
- Parking zone management (create, update, delete, list) — admin only for write operations
- Real-time available spot calculation (`total_capacity` minus active reservations)
- Race-condition-safe reservations using GORM database transactions and row-level locking (`SELECT ... FOR UPDATE`)
- Reservation lifecycle management (create, view own reservations, cancel)
- Admin view of all reservations across the system
- Centralized error handling with consistent JSON response structure
- Request validation via `go-playground/validator`

---

## 🛠️ Tech Stack

| Layer            | Technology                                   |
| ---------------- | -------------------------------------------- |
| Language         | Go 1.22+                                     |
| Web Framework    | Echo (`github.com/labstack/echo/v4`)         |
| ORM              | GORM (`gorm.io/gorm`) with PostgreSQL driver |
| Database         | PostgreSQL (NeonDB)                          |
| Auth             | JWT (`github.com/golang-jwt/jwt/v5`)         |
| Password Hashing | bcrypt (`golang.org/x/crypto/bcrypt`)        |
| Validation       | `go-playground/validator/v10`                |
| Deployment       | Render                                       |

---

## 🏛️ Architecture

The project follows a strict layered (clean) architecture. Each layer has a single responsibility, and requests flow downward through the stack:

```
HTTP Request
    ↓
Handler   → binds & validates DTOs, reads JWT claims from context, calls Service, returns JSON response
    ↓
Service   → business logic (password hashing, JWT generation, capacity rules), calls Repository
    ↓
Repository → all GORM database operations (CRUD, transactions, row locks)
    ↓
Models    → GORM structs mapped to PostgreSQL tables
```

**Why this separation matters:**

- Handlers never talk to the database directly — they only know about DTOs and the Service layer.
- Repositories never know about HTTP — they only know about GORM and the database.
- DTOs prevent internal GORM models (including password hashes) from ever being exposed in API responses.
- Dependency injection is wired manually in `main.go`: Repository → Service → Handler.

### Concurrency-safe reservations

The reservation endpoint is the core piece of business logic. To prevent a parking zone from going over capacity when multiple drivers book simultaneously, the repository wraps the check-and-create logic in a GORM transaction and locks the target zone row with `FOR UPDATE`:

```go
db.Transaction(func(tx *gorm.DB) error {
    var zone models.ParkingZone
    // Lock the zone row so concurrent requests queue up instead of racing
    if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&zone, zoneID).Error; err != nil {
        return err
    }
    // Count active reservations for this zone
    // If active_count < zone.total_capacity, create the reservation
    // Otherwise, return ErrZoneFull
    return nil
})
```

This guarantees that even if two requests hit the last available spot at the same millisecond, the second transaction waits for the first to commit, then sees the updated count and is correctly rejected.

---

## ⚙️ Setup & Local Development

### Prerequisites

- Go 1.22 or higher
- PostgreSQL database (local, or a NeonDB/Supabase instance)
- [Air](https://github.com/air-verse/air) (optional, for hot-reloading)

### 1. Clone the repository

```bash
git clone https://github.com/MahdiHDev/spotsync-api.git
cd spotsync-api
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

Create a `.env` file in the project root:

```env
PORT=8080
DATABASE_URL=postgres://user:password@host:5432/spotsync?sslmode=require
JWT_SECRET=your-secret-key-here
JWT_EXPIRY=24h
```

| Variable       | Description                                    |
| -------------- | ---------------------------------------------- |
| `PORT`         | Port the server listens on                     |
| `DATABASE_URL` | PostgreSQL connection string (NeonDB/Supabase) |
| `JWT_SECRET`   | Secret key used to sign and verify JWTs        |
| `JWT_EXPIRY`   | Token expiry duration (e.g. `24h`)             |

### 4. Run the server

Without hot-reload:

```bash
go run main.go
```

With hot-reload (Air):

```bash
air
```

The API will be available at `http://localhost:8080`.

---

## 📡 API Endpoints

### Auth

| Method | Endpoint                | Access        |
| ------ | ----------------------- | ------------- |
| POST   | `/api/v1/auth/register` | Public        |
| POST   | `/api/v1/auth/login`    | Public        |
| GET    | `/api/v1/auth/me`       | Authenticated |

### Parking Zones

| Method | Endpoint            | Access     |
| ------ | ------------------- | ---------- |
| POST   | `/api/v1/zones`     | Admin only |
| PUT    | `/api/v1/zones/:id` | Admin only |
| GET    | `/api/v1/zones`     | Public     |
| GET    | `/api/v1/zones/:id` | Public     |
| DELETE | `/api/v1/zones/:id` | Admin only |

### Reservations

| Method | Endpoint                               | Access                                |
| ------ | -------------------------------------- | ------------------------------------- |
| POST   | `/api/v1/reservations`                 | Authenticated (driver, admin)         |
| GET    | `/api/v1/reservations/my-reservations` | Authenticated                         |
| DELETE | `/api/v1/reservations/:id`             | Authenticated (own reservations only) |
| GET    | `/api/v1/reservations`                 | Admin only                            |

---

## 🎥 Interview Video

Link: `[add your Google Drive / YouTube unlisted link here]`

---

## 📄 License

This project was built as an academic assignment and is not licensed for commercial use.
