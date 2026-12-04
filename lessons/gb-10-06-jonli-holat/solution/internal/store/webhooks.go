package store

// Kiruvchi webhook'lar (GB-9.05). API imzoni tekshiradi (internal/webhook), keyin AcceptWebhook: takror boʻlmasa,
// ishni jobs navbatiga yozadi va darhol javob qaytaradi. Ishning oʻzini (MarkPaid) worker qiladi.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/abdurahmon27/bozor/internal/jobs"
	"github.com/abdurahmon27/bozor/internal/outbox"
	"github.com/jackc/pgx/v5"
)

// AcceptWebhook webhook-id'ni processed_webhooks'ga va ishni jobs'ga BITTA transaction'da yozadi.
// ID oldin kelgan boʻlsa (provayder qayta yubordi yoki kimdir takrorladi) — hech narsa yozilmaydi, dup = true.
// Ikkalasi bitta COMMIT'da: «ID yozildi-yu, ish yozilmadi» (yoki aksincha) holat boʻlmaydi (GB-9.04, quiz).
func (s *Store) AcceptWebhook(ctx context.Context, id, kind string, payload any) (dup bool, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx,
		"INSERT INTO processed_webhooks (id) VALUES ($1) ON CONFLICT DO NOTHING", id)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return true, nil // bu xabar allaqachon qabul qilingan
	}
	if err := jobs.Enqueue(ctx, tx, kind, payload); err != nil {
		return false, err
	}
	return false, tx.Commit(ctx)
}

// ErrNotPayable — buyurtma toʻlov qabul qiladigan holatda emas (masalan, bekor qilingan).
var ErrNotPayable = errors.New("buyurtma bu holatda toʻlov qabul qilmaydi")

// ErrAmountMismatch — provayder aytgan summa buyurtmaning jamisiga teng emas: buyurtma toʻlangan deb belgilanmaydi.
var ErrAmountMismatch = errors.New("toʻlov summasi buyurtma jamisiga teng emas")

// MarkPaid buyurtmani «tolandi» qiladi — faqat u «yangi» boʻlsa va summa order_items boʻyicha jamiga teng boʻlsa.
// Allaqachon «tolandi» boʻlsa — xato emas (job qayta bajarilsa ham natija oʻsha: idempotent).
// Yoʻq buyurtma — ErrOrderNotFound; summa mos emas — ErrAmountMismatch; boshqa holat — ErrNotPayable (uchalasi doimiy:
// qayta urinish yordam bermaydi). Baza xatosi oʻzgarmay qaytadi (vaqtinchalik boʻlishi mumkin).
func (s *Store) MarkPaid(ctx context.Context, orderID, amount int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `
		UPDATE orders o SET status = 'tolandi'
		WHERE o.id = $1 AND o.status = 'yangi'
		  AND $2 = (SELECT sum(i.quantity * i.unit_price) FROM order_items i WHERE i.order_id = o.id)`,
		orderID, amount)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 {
		if err := outbox.Add(ctx, tx, orderID, events.OrderStatusChanged, map[string]string{"status": "tolandi"}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	var status string
	var total int64
	err = tx.QueryRow(ctx, `
		SELECT o.status, coalesce(sum(i.quantity * i.unit_price), 0)::bigint
		FROM orders o LEFT JOIN order_items i ON i.order_id = o.id
		WHERE o.id = $1 GROUP BY o.status`, orderID).Scan(&status, &total)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("buyurtma %d: %w", orderID, ErrOrderNotFound)
	}
	if err != nil {
		return err // baza xatosi: vaqtinchalik boʻlishi mumkin (worker uni qayta urinadi)
	}
	if status == "tolandi" {
		return nil
	}
	if total != amount {
		return fmt.Errorf("buyurtma %d: jami %d, toʻlov %d: %w", orderID, total, amount, ErrAmountMismatch)
	}
	return fmt.Errorf("buyurtma %d holati %q: %w", orderID, status, ErrNotPayable)
}

// CleanupWebhooks keep'dan eski webhook ID'larini oʻchiradi. keep provayder bitta xabarni qayta yuborishi mumkin
// boʻlgan eng uzun muddatdan uzun boʻlsin (masalan, provayder 3 kun urinsa — 7 kun): aks holda kech kelgan qayta
// urinish yangi xabar deb qabul qilinadi. Eski soʻrovni qayta yuborish (replay) esa vaqt oynasida toʻxtaydi.
func (s *Store) CleanupWebhooks(ctx context.Context, keep time.Duration) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		"DELETE FROM processed_webhooks WHERE received_at < now() - $1::interval", keep)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
