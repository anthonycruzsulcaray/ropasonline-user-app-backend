package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/application"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/domain"
	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/constants"
)

type PurchaseRepository struct {
	connections databaseProvider
}

func NewPurchaseRepository(connections databaseProvider) *PurchaseRepository {
	return &PurchaseRepository{connections: connections}
}

func (r *PurchaseRepository) Create(ctx context.Context, purchase domain.Purchase) error {
	db, err := r.connections.Database(ctx, constants.DBRopasOnline)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return databaseError(ctx, "iniciar registro de compra", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `INSERT INTO purchases (uuid, user_uuid, currency, created_at)
		SELECT $1, uuid, $3, $4 FROM users WHERE uuid = $2`, purchase.Uuid, purchase.UserUuid, purchase.Currency, purchase.CreatedAt)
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

func (r *PurchaseRepository) GetByUuid(ctx context.Context, userUuid, purchaseUuid string) (domain.Purchase, error) {
	purchases, err := r.queryPurchases(ctx, constants.DBRopasOnline, `	SELECT p.uuid, p.user_uuid, p.currency, p.created_at,
	i.name, i.size, i.color, i.quantity, i.unit_price_minor
	FROM purchases p JOIN purchase_items i ON i.purchase_uuid = p.uuid
	WHERE p.user_uuid = $1 AND p.uuid = $2 ORDER BY i.position`, userUuid, purchaseUuid)
	if err != nil {
		return domain.Purchase{}, err
	}
	if len(purchases) == 0 {
		return domain.Purchase{}, application.ErrPurchaseNotFound
	}
	return purchases[0], nil
}

func (r *PurchaseRepository) List(ctx context.Context, userUuid string, limit, offset int) ([]domain.Purchase, error) {
	return r.queryPurchases(ctx, constants.DBRopasOnline, `WITH page AS (
		SELECT uuid, user_uuid, currency, created_at FROM purchases
		WHERE user_uuid = $1 ORDER BY created_at DESC, uuid DESC LIMIT $2 OFFSET $3
	)
	SELECT p.uuid, p.user_uuid, p.currency, p.created_at, i.name, i.size, i.color, i.quantity, i.unit_price_minor
	FROM page p JOIN purchase_items i ON i.purchase_uuid = p.uuid
	ORDER BY p.created_at DESC, p.uuid DESC, i.position`, userUuid, limit, offset)
}

func (r *PurchaseRepository) Update(ctx context.Context, purchase domain.Purchase) (domain.Purchase, error) {
	db, err := r.connections.Database(ctx, constants.DBRopasOnline)
	if err != nil {
		return domain.Purchase{}, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Purchase{}, databaseError(ctx, "iniciar actualización de compra", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `UPDATE purchases SET currency = $3 WHERE user_uuid = $1 AND uuid = $2
		RETURNING created_at`, purchase.UserUuid, purchase.Uuid, purchase.Currency).Scan(&purchase.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Purchase{}, application.ErrPurchaseNotFound
	}
	if err != nil {
		return domain.Purchase{}, databaseError(ctx, "actualizar compra", err)
	}
	purchase.CreatedAt = purchase.CreatedAt.UTC()
	if _, err := tx.ExecContext(ctx, `DELETE FROM purchase_items WHERE purchase_uuid = $1`, purchase.Uuid); err != nil {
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

func (r *PurchaseRepository) Delete(ctx context.Context, userUuid, purchaseUuid string) error {
	db, err := r.connections.Database(ctx, constants.DBRopasOnline)
	if err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, `DELETE FROM purchases WHERE user_uuid = $1 AND uuid = $2`, userUuid, purchaseUuid)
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
			(purchase_uuid, position, name, size, color, quantity, unit_price_minor)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, purchase.Uuid, i, item.Name, item.Size,
			item.Color, item.Quantity, item.UnitPriceMinor)
		if err != nil {
			return databaseError(ctx, "guardar prenda", err)
		}
	}
	return nil
}

func (r *PurchaseRepository) queryPurchases(ctx context.Context, databaseName, query string, args ...interface{}) ([]domain.Purchase, error) {
	db, err := r.connections.Database(ctx, databaseName)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, databaseError(ctx, "consultar compras", err)
	}
	defer rows.Close()
	purchases := make([]domain.Purchase, 0)
	for rows.Next() {
		var purchase domain.Purchase
		var item domain.PurchaseItem
		if err := rows.Scan(&purchase.Uuid, &purchase.UserUuid, &purchase.Currency, &purchase.CreatedAt,
			&item.Name, &item.Size, &item.Color, &item.Quantity, &item.UnitPriceMinor); err != nil {
			return nil, databaseError(ctx, "leer compra", err)
		}
		purchase.CreatedAt = purchase.CreatedAt.UTC()
		if len(purchases) == 0 || purchases[len(purchases)-1].Uuid != purchase.Uuid {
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
