package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
)

type PurchaseRepository struct {
	db *sql.DB
}

func NewPurchaseRepository(db *sql.DB) *PurchaseRepository {
	return &PurchaseRepository{db: db}
}

func (r *PurchaseRepository) Create(ctx context.Context, purchase domain.Purchase) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return databaseError(ctx, "iniciar registro de compra", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `INSERT INTO purchases (id, user_id, currency, created_at)
		SELECT $1, id, $3, $4 FROM users WHERE id = $2`, purchase.ID, purchase.UserID, purchase.Currency, purchase.CreatedAt)
	if err != nil {
		return databaseError(ctx, "registrar compra", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return databaseError(ctx, "comprobar usuario de la compra", err)
	}
	if count == 0 {
		return application.ErrUserNotFound
	}
	if err := insertItems(ctx, tx, purchase); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return databaseError(ctx, "confirmar compra", err)
	}
	return nil
}

func (r *PurchaseRepository) GetByID(ctx context.Context, userID, id string) (domain.Purchase, error) {
	purchases, err := r.queryPurchases(ctx, `SELECT p.id, p.user_id, p.currency, p.created_at,
		i.name, i.size, i.color, i.quantity, i.unit_price_minor
		FROM purchases p JOIN purchase_items i ON i.purchase_id = p.id
		WHERE p.user_id = $1 AND p.id = $2 ORDER BY i.position`, userID, id)
	if err != nil {
		return domain.Purchase{}, err
	}
	if len(purchases) == 0 {
		return domain.Purchase{}, application.ErrPurchaseNotFound
	}
	return purchases[0], nil
}

func (r *PurchaseRepository) List(ctx context.Context, userID string, limit, offset int) ([]domain.Purchase, error) {
	return r.queryPurchases(ctx, `WITH page AS (
		SELECT id, user_id, currency, created_at FROM purchases
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3
	)
	SELECT p.id, p.user_id, p.currency, p.created_at, i.name, i.size, i.color, i.quantity, i.unit_price_minor
	FROM page p JOIN purchase_items i ON i.purchase_id = p.id
	ORDER BY p.created_at DESC, p.id DESC, i.position`, userID, limit, offset)
}

func (r *PurchaseRepository) Update(ctx context.Context, purchase domain.Purchase) (domain.Purchase, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Purchase{}, databaseError(ctx, "iniciar actualización de compra", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `UPDATE purchases SET currency = $3 WHERE user_id = $1 AND id = $2
		RETURNING created_at`, purchase.UserID, purchase.ID, purchase.Currency).Scan(&purchase.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Purchase{}, application.ErrPurchaseNotFound
	}
	if err != nil {
		return domain.Purchase{}, databaseError(ctx, "actualizar compra", err)
	}
	purchase.CreatedAt = purchase.CreatedAt.UTC()
	if _, err := tx.ExecContext(ctx, `DELETE FROM purchase_items WHERE purchase_id = $1`, purchase.ID); err != nil {
		return domain.Purchase{}, databaseError(ctx, "reemplazar prendas", err)
	}
	if err := insertItems(ctx, tx, purchase); err != nil {
		return domain.Purchase{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Purchase{}, databaseError(ctx, "confirmar actualización de compra", err)
	}
	return purchase, nil
}

func (r *PurchaseRepository) Delete(ctx context.Context, userID, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM purchases WHERE user_id = $1 AND id = $2`, userID, id)
	if err != nil {
		return databaseError(ctx, "eliminar compra", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return databaseError(ctx, "comprobar compra eliminada", err)
	}
	if count == 0 {
		return application.ErrPurchaseNotFound
	}
	return nil
}

func insertItems(ctx context.Context, tx *sql.Tx, purchase domain.Purchase) error {
	for i, item := range purchase.Items {
		_, err := tx.ExecContext(ctx, `INSERT INTO purchase_items
			(purchase_id, position, name, size, color, quantity, unit_price_minor)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, purchase.ID, i, item.Name, item.Size,
			item.Color, item.Quantity, item.UnitPriceMinor)
		if err != nil {
			return databaseError(ctx, "guardar prenda", err)
		}
	}
	return nil
}

func (r *PurchaseRepository) queryPurchases(ctx context.Context, query string, args ...interface{}) ([]domain.Purchase, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, databaseError(ctx, "consultar compras", err)
	}
	defer rows.Close()
	purchases := make([]domain.Purchase, 0)
	for rows.Next() {
		var purchase domain.Purchase
		var item domain.PurchaseItem
		if err := rows.Scan(&purchase.ID, &purchase.UserID, &purchase.Currency, &purchase.CreatedAt,
			&item.Name, &item.Size, &item.Color, &item.Quantity, &item.UnitPriceMinor); err != nil {
			return nil, databaseError(ctx, "leer compra", err)
		}
		purchase.CreatedAt = purchase.CreatedAt.UTC()
		if len(purchases) == 0 || purchases[len(purchases)-1].ID != purchase.ID {
			purchases = append(purchases, purchase)
		}
		last := &purchases[len(purchases)-1]
		last.Items = append(last.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, databaseError(ctx, "leer compras", err)
	}
	return purchases, nil
}
