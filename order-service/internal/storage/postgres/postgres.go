package postgres

import (
	"context"
	"fmt"
	"time"

	"order-service/internal/domain/models/order"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Storage struct {
	DB *pgxpool.Pool
}

type StorageWrapper struct {}

func NewStorage(url string) (*Storage, error) {
	const op = "storage.postgres.NewStorage"
	DB, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	if err := DB.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}

	return &Storage{DB: DB}, nil
}

func NewStorageWrapper() *StorageWrapper {
	return &StorageWrapper{}
}

func (s *Storage) SaveOrder(
		userId 	  int64,
		price     decimal.Decimal,
		amount    decimal.Decimal,
		remaining decimal.Decimal,
		side      order.SideType,
		orderType order.OrderType,	
		status 	  order.StatusType,
		createdAt time.Time,
		updatedAt time.Time,
) (int64, error) {
	op := "storage.postgres.SaveOrder"

	query := `INSERT INTO orders(
		user_id, 
		price, 
		amount, 
		remaining, 
		side, 
		order_type, 
		order_status, 
		created_at, 
		updated_at
		) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`

	var id int64

	err := s.DB.QueryRow(context.Background(), query, 
		userId, 
		price, 
		amount,
		remaining,
		side,
		orderType,
		status,
		createdAt,
		updatedAt,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", op, err)
	}

	return id, nil
}

func (s *Storage)ChangeOrderStatus(orderId int64, status order.StatusType) error {
	op := "storage.postgres.ChangeOrderStatus"

	query := `UPDATE orders SET order_status = $1 WHERE id = $2`

	if _, err := s.DB.Exec(context.Background(), query, status, orderId); err != nil {
		return fmt.Errorf("%s: %v", op, err)
	} //TODO: handle the pgconn.CommandTag

	return nil
}