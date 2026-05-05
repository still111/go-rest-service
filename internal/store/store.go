package store

import (
	"context"

	"github.com/google/uuid"

	"go-rest-service/internal/model"
)

type Store interface {
	Create(ctx context.Context, sub model.Subscription) error
	Get(ctx context.Context, id uuid.UUID) (model.Subscription, bool, error)
	Replace(ctx context.Context, sub model.Subscription) (bool, error)
	Delete(ctx context.Context, id uuid.UUID) (bool, error)
	List(ctx context.Context, userID *uuid.UUID) ([]model.Subscription, error)
}
