// Package outbox — transactional outbox (GB-9.04).
//
// Muammo (dual write): buyurtma Postgres'ga, event esa boshqa servisga ketadi — ikki tizim, umumiy transaction yoʻq.
// Qaysi tartibda yozmang, jarayon ikkisining orasida oʻlsa, bittasi bor, ikkinchisi yoʻq (cmd/dualwrite).
//
// Yechim: event ham Postgres'ga, buyurtma bilan BITTA transaction'da, outbox jadvaliga yoziladi (Add). Keyin alohida
// jarayon — relay (Relay.Once, cmd/relay) — yuborilmagan event'larni oladi, qabul qiluvchiga yuboradi va sent_at'ni
// qoʻyadi. Yuborish va belgilash orasida relay oʻlsa, event yana yuboriladi: kafolat at-least-once, demak qabul
// qiluvchi takrorni event ID boʻyicha tashlab yuboradi (cmd/yetkazish: processed_events).
//
// Manba: microservices.io, «Pattern: Transactional outbox» — https://microservices.io/patterns/data/transactional-outbox.html
package outbox

import (
	"context"
	"encoding/json"
	"github.com/abdurahmon27/bozor/internal/tracing"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"time"

	"github.com/abdurahmon27/bozor/internal/events"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Channel — LISTEN/NOTIFY kanali. Add COMMIT'dan keyin relay'ni uygʻotadi; bu faqat kechikishni qisqartiradi,
// yetkazish kafolati — outbox jadvali (xabar yoʻqolsa ham, relay keyingi soʻrovda oladi).
const Channel = "outbox"

// Add tx ichida yangi event yozadi. tx oladi, pool emas: event uni yaratgan yozuv (buyurtma) bilan birga COMMIT
// boʻladi yoki birga bekor boʻladi. payload JSON'ga aylantiriladi (pgx jsonb uchun json.Marshal qiladi).
// NOTIFY ham shu transaction'niki: Postgres uni faqat COMMIT'dan keyin yetkazadi, ROLLBACK'da — yoʻq.
func Add(ctx context.Context, tx pgx.Tx, orderID int64, typ string, payload any) error {
	carrier := tracing.Carrier(ctx)
	_, err := tx.Exec(ctx,
		"INSERT INTO outbox (order_id, type, payload, traceparent, tracestate) VALUES ($1, $2, $3, $4, $5)", orderID, typ, payload, carrier["traceparent"], carrier["tracestate"])
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "NOTIFY "+Channel)
	return err
}

// Claimed — relay olgan event va uni yozgan transaction boshlangan vaqt (kechikishni oʻlchash uchun).
type Claimed struct {
	events.Event
	CreatedAt   time.Time
	Traceparent string
	Tracestate  string
}

// Claim n tagacha yuborilmagan event'ni id tartibida oladi va ularni tx'ga qulflaydi (FOR UPDATE SKIP LOCKED,
// GB-9.01): boshqa relay ularni shu paytda olmaydi, oʻtkazib yuboradi. Qulf tx tugaguncha turadi: relay oʻlsa,
// ulanish uziladi, Postgres tx'ni bekor qiladi va qulf yechiladi — event'lar yana olinadi.
//
// TARTIB (GB-9.04 vazifasi): bitta buyurtmaning event'lari yaratilgan tartibda ketadi. Event faqat shu buyurtmaning
// undan oldingi (id kichik) event'lari hammasi yuborilgan boʻlsa olinadi (NOT EXISTS). Oldingisi boshqa relay'da
// qulflangan boʻlsa ham u hali sent_at IS NULL — demak keyingisi kutadi. Natija: har buyurtmadan bittadan, eng
// eskisi. Bitta buyurtmaning event'lari orders qatori qulfi ostida yoziladi (UpdateNote: UPDATE orders), shuning
// uchun id tartibi COMMIT tartibiga mos.
func Claim(ctx context.Context, tx pgx.Tx, n int) ([]Claimed, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, order_id, type, payload, created_at, traceparent, tracestate FROM outbox o
		WHERE sent_at IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM outbox prev
		      WHERE prev.order_id = o.order_id
		        AND prev.id < o.id
		        AND prev.sent_at IS NULL)
		ORDER BY id LIMIT $1
		FOR UPDATE SKIP LOCKED`, n)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Claimed, error) {
		var c Claimed
		var payload []byte
		err := row.Scan(&c.ID, &c.OrderID, &c.Type, &payload, &c.CreatedAt, &c.Traceparent, &c.Tracestate)
		c.Payload = json.RawMessage(payload)
		return c, err
	})
}

// Publisher — event'ni qabul qiluvchiga yetkazadi (events.Publisher; testlarda soxtasi).
type Publisher interface {
	Publish(ctx context.Context, e events.Event) error
}

// Relay — outbox'dan event'larni olib, yuboradigan jarayonning yadrosi (cmd/relay).
type Relay struct {
	Pool  *pgxpool.Pool
	Pub   Publisher
	Batch int // bitta Once'da koʻpi bilan shuncha event

	// AfterPublish — faqat sinov uchun (cmd/relay -oldir, testlar): yuborishdan keyin, sent_at yozilishidan oldin
	// chaqiriladi. Ishlab turgan relay'da nil.
	AfterPublish func(events.Event)
	// Sent — har yuborilgan event'dan keyin (log uchun); nil boʻlishi mumkin.
	Sent func(Claimed)
}

// Once bitta tsikl: transaction ochadi, event'larni oladi (Claim), har birini yuboradi va sent_at qoʻyadi, COMMIT.
// Yuborish xato bersa, qolganlari keyingi safarga qoladi (shu batch ichida tartib saqlansin): shu paytgacha yuborilganlar COMMIT
// boʻladi, xato qaytadi. Nechta event yuborilganini qaytaradi.
func (r *Relay) Once(ctx context.Context) (int, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	evs, err := Claim(ctx, tx, r.Batch)
	if err != nil {
		return 0, err
	}
	sent := 0
	var pubErr error
	for _, e := range evs {
		if pubErr = r.deliver(ctx, tx, e); pubErr != nil {
			break // keyingilari kutadi: shu event'dan oldin ketmasin
		}
		sent++
		if r.Sent != nil {
			r.Sent(e)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return sent, pubErr
}

// Cleanup yuborilganiga keep'dan koʻp vaqt oʻtgan event'larni oʻchiradi (outbox cheksiz oʻsmasin). Yuborilmaganlarga
// tegmaydi. processed_events saqlanish muddati takror kelishi mumkin boʻlgan butun oynani qoplasin; keepning oʻzi yetarli emas.
func Cleanup(ctx context.Context, pool *pgxpool.Pool, keep time.Duration) (int64, error) {
	tag, err := pool.Exec(ctx,
		"DELETE FROM outbox WHERE sent_at < now() - $1::interval", keep)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// Claim SQL row kontekstini hali bilmaydi: alohida trace. Publish va mark — consumer bolalari.
// Har event alohida extract qilinadi; oldingi event context'i keyingisiga oʻtmaydi.
func (r *Relay) deliver(ctx context.Context, tx pgx.Tx, e Claimed) error {
	ctx = tracing.WorkerContext(ctx, e.Traceparent, e.Tracestate)
	ctx, span := otel.Tracer("bozor/outbox").Start(ctx, "outbox.deliver", trace.WithSpanKind(trace.SpanKindConsumer))
	defer span.End()
	if err := r.Pub.Publish(ctx, e.Event); err != nil {
		span.SetStatus(codes.Error, "Event yuborilmadi")
		return err
	}
	if r.AfterPublish != nil {
		r.AfterPublish(e.Event)
	}
	_, err := tx.Exec(ctx, "UPDATE outbox SET sent_at = now() WHERE id = $1", e.ID)
	if err != nil {
		span.SetStatus(codes.Error, "Event belgilanmadi")
	}
	return err
}
