package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/google/uuid"
)

var ErrPurchaseNotFound = errors.New("compra no encontrada")

type PurchaseRepository interface {
	Create(ctx context.Context, purchase domain.Purchase) error
	GetByUuid(ctx context.Context, userUuid, purchaseUuid string) (domain.Purchase, error)
	List(ctx context.Context, userUuid string, limit, offset int) ([]domain.Purchase, error)
	Update(ctx context.Context, purchase domain.Purchase) (domain.Purchase, error)
	Delete(ctx context.Context, userUuid, purchaseUuid string) error
}

type PurchaseService struct {
	purchases PurchaseRepository
}

func NewPurchaseService(purchases PurchaseRepository) *PurchaseService {
	return &PurchaseService{purchases: purchases}
}

func (s *PurchaseService) Create(ctx context.Context, userUuid, currency string, items []domain.PurchaseItem) (domain.Purchase, error) {
	purchaseUuid := uuid.NewString()
	purchase, err := domain.NewPurchase(purchaseUuid, userUuid, currency, items, time.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return domain.Purchase{}, err
	}
	if err := s.purchases.Create(ctx, purchase); err != nil {
		return domain.Purchase{}, fmt.Errorf("guardar compra: %w", err)
	}
	return purchase, nil
}

func (s *PurchaseService) GetByUuid(ctx context.Context, userUuid, purchaseUuid string) (domain.Purchase, error) {
	return s.purchases.GetByUuid(ctx, userUuid, purchaseUuid)
}

func (s *PurchaseService) List(ctx context.Context, userUuid string, limit, offset int) ([]domain.Purchase, error) {
	return s.purchases.List(ctx, userUuid, limit, offset)
}

func (s *PurchaseService) Update(ctx context.Context, userUuid, purchaseUuid, currency string, items []domain.PurchaseItem) (domain.Purchase, error) {
	purchase, err := domain.NewPurchase(purchaseUuid, userUuid, currency, items, time.Time{})
	if err != nil {
		return domain.Purchase{}, err
	}
	return s.purchases.Update(ctx, purchase)
}

func (s *PurchaseService) Delete(ctx context.Context, userUuid, purchaseUuid string) error {
	return s.purchases.Delete(ctx, userUuid, purchaseUuid)
}
