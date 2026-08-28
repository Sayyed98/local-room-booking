# Local Room Booking

The project contains independent User and Room services. Phase 2 adds identity, JWT authentication, refresh-token rotation, and role-based authorization to User service.

## Run locally

```bash
cp .env.example .env
docker compose up --build
```

- User service: `GET http://localhost:8081/health`
- Room service: `GET http://localhost:8082/health`

The Room service now manages property and room inventory. Booking, availability, and payment APIs are not implemented yet.

## Phase 2 user endpoints

- `POST /api/v1/auth/register` — accepts `email`, `password`, `first_name`, `last_name`, optional `phone`, and optional role (`customer` or `owner`).
- `POST /api/v1/auth/login` — returns a 15-minute access token and a seven-day refresh token.
- `POST /api/v1/auth/refresh` — exchanges and rotates a refresh token.
- `POST /api/v1/auth/logout` — revokes a refresh token.
- `GET /api/v1/users/me` — requires `Authorization: Bearer <access-token>`.

Database migration SQL lives in `services/user-service/migrations` and is applied idempotently when User service starts.

## Room inventory endpoints

Public endpoints:

- `GET /api/v1/rooms?city=Delhi&guests=2&page=1&page_size=20`
- `GET /api/v1/rooms/:roomID`

Owner or admin endpoints require a User service access token:

- `POST /api/v1/properties`
- `GET /api/v1/properties/mine`
- `POST /api/v1/properties/:propertyID/rooms`

The Room service applies its property and room schema from `services/room-service/migrations` at startup.
