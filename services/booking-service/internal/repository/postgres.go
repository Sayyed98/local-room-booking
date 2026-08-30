package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/local-room-booking/booking-service/internal/domain"
)

var ( ErrNotFound = errors.New("not found"); ErrUnavailable = errors.New("room unavailable") )
type BookingRepository interface { Create(context.Context, *domain.Booking) error; IsAvailable(context.Context, string, time.Time, time.Time) (bool, error); ListForCustomer(context.Context, string) ([]domain.Booking, error); Cancel(context.Context, string, string) error }
type PostgresBookingRepository struct { pool *pgxpool.Pool }
func NewPostgresBookingRepository(pool *pgxpool.Pool) *PostgresBookingRepository { return &PostgresBookingRepository{pool:pool} }
func (r *PostgresBookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	booking.ID, booking.Reference = uuid.NewString(), "RB-"+uuid.NewString()[:8]
	err := r.pool.QueryRow(ctx, `INSERT INTO bookings (id, booking_reference, customer_id, room_id, property_id, check_in_date, check_out_date, guests_count, price_per_night, total_amount, currency, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING created_at`, booking.ID, booking.Reference, booking.CustomerID, booking.RoomID, booking.PropertyID, booking.CheckInDate, booking.CheckOutDate, booking.GuestsCount, booking.PricePerNight, booking.TotalAmount, booking.Currency, booking.Status).Scan(&booking.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23P01" { return ErrUnavailable }
	if err != nil { return fmt.Errorf("create booking: %w", err) }
	return nil
}
func (r *PostgresBookingRepository) IsAvailable(ctx context.Context, roomID string, checkIn, checkOut time.Time) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM bookings WHERE room_id=$1 AND status IN ('pending','confirmed') AND check_in_date < $3 AND check_out_date > $2)`, roomID, checkIn, checkOut).Scan(&exists)
	return !exists, err
}
func (r *PostgresBookingRepository) ListForCustomer(ctx context.Context, customerID string) ([]domain.Booking, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, booking_reference, customer_id, room_id, property_id, check_in_date, check_out_date, guests_count, price_per_night, total_amount, currency, status, cancellation_reason, created_at FROM bookings WHERE customer_id=$1 ORDER BY created_at DESC`, customerID)
	if err != nil { return nil, err }; defer rows.Close(); bookings:=make([]domain.Booking,0)
	for rows.Next(){ booking,err:=scan(rows); if err!=nil{return nil,err}; bookings=append(bookings,*booking) }; return bookings,rows.Err()
}
func (r *PostgresBookingRepository) Cancel(ctx context.Context, bookingID, customerID string) error {
	command, err := r.pool.Exec(ctx, `UPDATE bookings SET status='cancelled', updated_at=NOW() WHERE id=$1 AND customer_id=$2 AND status IN ('pending','confirmed')`,bookingID,customerID)
	if err != nil{return err}; if command.RowsAffected()==0{return ErrNotFound}; return nil
}
type scanner interface { Scan(...any) error }
func scan(row scanner)(*domain.Booking,error){ booking:=&domain.Booking{}; err:=row.Scan(&booking.ID,&booking.Reference,&booking.CustomerID,&booking.RoomID,&booking.PropertyID,&booking.CheckInDate,&booking.CheckOutDate,&booking.GuestsCount,&booking.PricePerNight,&booking.TotalAmount,&booking.Currency,&booking.Status,&booking.CancellationReason,&booking.CreatedAt); return booking,err }
