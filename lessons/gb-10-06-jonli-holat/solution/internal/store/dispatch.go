package store

import (
	"context"
	"fmt"
	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/outbox"
)

// DispatchOrder is the local delivery simulator: payment remains MarkPaid's responsibility.
// The ownership check and row lock preserve ordering for this order, not globally across orders.
func (s *Store) DispatchOrder(ctx context.Context, id, userID int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE orders SET status='yuborildi' WHERE id=$1 AND user_id=$2 AND status='tolandi'`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("egasi va tolangan holat kerak")
	}
	if err := outbox.Add(ctx, tx, id, events.OrderStatusChanged, map[string]string{"status": "yuborildi"}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
