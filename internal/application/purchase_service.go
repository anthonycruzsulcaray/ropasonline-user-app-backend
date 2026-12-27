package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
)

var ErrPurchaseNotFound = errors.New("compra no encontrada")

type PurchaseRepository interface {
	Create(ctx context.Context, purchase domain.Purchase) error
	GetByID(ctx context.Context, userID, id string) (domain.Purchase, error)
	List(ctx context.Context, userID string, limit, offset int) ([]domain.Purchase, error)
	Update(ctx context.Context, purchase domain.Purchase) (domain.Purchase, error)
	Delete(ctx context.Context, userID, id string) error
}

type PurchaseService struct {
	purchases PurchaseRepository
}

func NewPurchaseService(purchases PurchaseRepository) *PurchaseService {
	return &PurchaseService{purchases: purchases}
}

func (s *PurchaseService) Create(ctx context.Context, userID, currency string, items []domain.PurchaseItem) (domain.Purchase, error) {
	id, err := newID()
	if err != nil {
		return domain.Purchase{}, fmt.Errorf("generar identificador de compra: %w", err)
	}
	purchase, err := domain.NewPurchase(id, userID, currency, items, time.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return domain.Purchase{}, err
	}
	if err := s.purchases.Create(ctx, purchase); err != nil {
		return domain.Purchase{}, fmt.Errorf("guardar compra: %w", err)
	}
	return purchase, nil
}

func (s *PurchaseService) GetByID(ctx context.Context, userID, id string) (domain.Purchase, error) {
	return s.purchases.GetByID(ctx, userID, id)
}

func (s *PurchaseService) List(ctx context.Context, userID string, limit, offset int) ([]domain.Purchase, error) {
	return s.purchases.List(ctx, userID, limit, offset)
}

func (s *PurchaseService) Update(ctx context.Context, userID, id, currency string, items []domain.PurchaseItem) (domain.Purchase, error) {
	purchase, err := domain.NewPurchase(id, userID, currency, items, time.Time{})
	if err != nil {
		return domain.Purchase{}, err
	}
	return s.purchases.Update(ctx, purchase)
}

func (s *PurchaseService) Delete(ctx context.Context, userID, id string) error {
	return s.purchases.Delete(ctx, userID, id)
}
