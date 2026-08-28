package service

import (
	"context"
	"strings"

	"github.com/local-room-booking/room-service/internal/domain"
	"github.com/local-room-booking/room-service/internal/repository"
)

type RoomService struct{ repository repository.RoomRepository }

func NewRoomService(repository repository.RoomRepository) *RoomService {
	return &RoomService{repository: repository}
}

func (s *RoomService) CreateProperty(ctx context.Context, ownerID string, input domain.CreatePropertyInput) (*domain.Property, error) {
	input.Name, input.City = strings.TrimSpace(input.Name), strings.TrimSpace(input.City)
	return s.repository.CreateProperty(ctx, ownerID, input)
}

func (s *RoomService) ListOwnerProperties(ctx context.Context, ownerID string) ([]domain.Property, error) {
	return s.repository.ListOwnerProperties(ctx, ownerID)
}

func (s *RoomService) CreateRoom(ctx context.Context, propertyID, ownerID string, input domain.CreateRoomInput) (*domain.Room, error) {
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	return s.repository.CreateRoom(ctx, propertyID, ownerID, input)
}

func (s *RoomService) GetRoom(ctx context.Context, roomID string) (*domain.Room, error) {
	return s.repository.GetRoom(ctx, roomID)
}

func (s *RoomService) SearchRooms(ctx context.Context, filter domain.SearchFilter) ([]domain.Room, error) {
	filter.City = strings.TrimSpace(filter.City)
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	return s.repository.SearchRooms(ctx, filter)
}
