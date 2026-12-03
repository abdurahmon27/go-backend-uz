package store

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

// Card — ommaviy narxnoma. Stock va shaxsiy maydonlar ataylab yoʻq.
type Card struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

func (s *Store) Card(ctx context.Context, id int64) (Card, error) {
	var c Card
	err := s.pool.QueryRow(ctx, "SELECT id, name, price FROM products WHERE id = $1", id).Scan(&c.ID, &c.Name, &c.Price)
	if errors.Is(err, pgx.ErrNoRows) {
		return Card{}, ErrNotFound
	}
	return c, err
}

// Exec — bitta UPDATE: qaytganida uning implicit transaction'i commit boʻlgan.
func (s *Store) UpdatePrice(ctx context.Context, id, price int64) error {
	if price <= 0 || price > maxPrice {
		return fmt.Errorf("%w: narx chegaradan tashqari", ErrBadProduct)
	}
	tag, err := s.pool.Exec(ctx, "UPDATE products SET price = $2 WHERE id = $1", id, price)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
