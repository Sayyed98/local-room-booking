package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/local-room-booking/room-service/internal/domain"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
)

type RoomRepository interface {
	CreateProperty(context.Context, string, domain.CreatePropertyInput) (*domain.Property, error)
	ListOwnerProperties(context.Context, string) ([]domain.Property, error)
	CreateRoom(context.Context, string, string, domain.CreateRoomInput) (*domain.Room, error)
	GetRoom(context.Context, string) (*domain.Room, error)
	SearchRooms(context.Context, domain.SearchFilter) ([]domain.Room, error)
}

type PostgresRoomRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRoomRepository(pool *pgxpool.Pool) *PostgresRoomRepository {
	return &PostgresRoomRepository{pool: pool}
}

func (r *PostgresRoomRepository) CreateProperty(ctx context.Context, ownerID string, input domain.CreatePropertyInput) (*domain.Property, error) {
	property := &domain.Property{ID: uuid.NewString(), OwnerID: ownerID, Name: input.Name, Description: input.Description, AddressLine: input.AddressLine, City: input.City, State: input.State, Country: input.Country, PostalCode: input.PostalCode, Status: "active"}
	err := r.pool.QueryRow(ctx, `INSERT INTO properties (id, owner_id, name, description, address_line, city, state, country, postal_code, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING created_at`,
		property.ID, property.OwnerID, property.Name, property.Description, property.AddressLine, property.City, property.State, property.Country, property.PostalCode, property.Status).Scan(&property.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create property: %w", err)
	}
	return property, nil
}

func (r *PostgresRoomRepository) ListOwnerProperties(ctx context.Context, ownerID string) ([]domain.Property, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, owner_id, name, description, address_line, city, state, country, postal_code, status, created_at
		FROM properties WHERE owner_id = $1 ORDER BY created_at DESC`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list properties: %w", err)
	}
	defer rows.Close()

	properties := make([]domain.Property, 0)
	for rows.Next() {
		property, err := scanProperty(rows)
		if err != nil {
			return nil, err
		}
		properties = append(properties, *property)
	}
	return properties, rows.Err()
}

func (r *PostgresRoomRepository) CreateRoom(ctx context.Context, propertyID, ownerID string, input domain.CreateRoomInput) (*domain.Room, error) {
	room := &domain.Room{ID: uuid.NewString(), PropertyID: propertyID, Name: input.Name, Description: input.Description, RoomType: input.RoomType, MaxGuests: input.MaxGuests, TotalUnits: input.TotalUnits, BasePrice: input.BasePrice, Currency: input.Currency, Status: "active"}
	err := r.pool.QueryRow(ctx, `INSERT INTO rooms (id, property_id, name, description, room_type, max_guests, total_units, base_price, currency, status)
		SELECT $1, p.id, $2, $3, $4, $5, $6, $7, $8, $9 FROM properties p WHERE p.id = $10 AND p.owner_id = $11
		RETURNING created_at`, room.ID, room.Name, room.Description, room.RoomType, room.MaxGuests, room.TotalUnits, room.BasePrice, room.Currency, room.Status, propertyID, ownerID).Scan(&room.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("create room: %w", err)
	}
	return room, nil
}

func (r *PostgresRoomRepository) GetRoom(ctx context.Context, roomID string) (*domain.Room, error) {
	row := r.pool.QueryRow(ctx, `SELECT r.id, r.property_id, p.name, p.city, r.name, r.description, r.room_type, r.max_guests, r.total_units, r.base_price, r.currency, r.status, r.created_at
		FROM rooms r JOIN properties p ON p.id = r.property_id WHERE r.id = $1 AND r.status = 'active' AND p.status = 'active'`, roomID)
	room, err := scanRoom(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return room, err
}

func (r *PostgresRoomRepository) SearchRooms(ctx context.Context, filter domain.SearchFilter) ([]domain.Room, error) {
	rows, err := r.pool.Query(ctx, `SELECT r.id, r.property_id, p.name, p.city, r.name, r.description, r.room_type, r.max_guests, r.total_units, r.base_price, r.currency, r.status, r.created_at
		FROM rooms r JOIN properties p ON p.id = r.property_id
		WHERE r.status = 'active' AND p.status = 'active' AND ($1 = '' OR LOWER(p.city) = LOWER($1)) AND ($2 = 0 OR r.max_guests >= $2)
		ORDER BY r.created_at DESC LIMIT $3 OFFSET $4`, filter.City, filter.Guests, filter.PageSize, (filter.Page-1)*filter.PageSize)
	if err != nil {
		return nil, fmt.Errorf("search rooms: %w", err)
	}
	defer rows.Close()

	rooms := make([]domain.Room, 0)
	for rows.Next() {
		room, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, *room)
	}
	return rooms, rows.Err()
}

type scanner interface{ Scan(...any) error }

func scanProperty(row scanner) (*domain.Property, error) {
	property := &domain.Property{}
	err := row.Scan(&property.ID, &property.OwnerID, &property.Name, &property.Description, &property.AddressLine, &property.City, &property.State, &property.Country, &property.PostalCode, &property.Status, &property.CreatedAt)
	return property, err
}

func scanRoom(row scanner) (*domain.Room, error) {
	room := &domain.Room{}
	err := row.Scan(&room.ID, &room.PropertyID, &room.PropertyName, &room.City, &room.Name, &room.Description, &room.RoomType, &room.MaxGuests, &room.TotalUnits, &room.BasePrice, &room.Currency, &room.Status, &room.CreatedAt)
	return room, err
}
