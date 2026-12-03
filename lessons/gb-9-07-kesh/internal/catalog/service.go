package catalog

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/abdurahmon27/bozor/internal/store"
	"golang.org/x/sync/singleflight"
)

type Repository interface {
	Card(context.Context, int64) (store.Card, error)
	UpdatePrice(context.Context, int64, int64) error
	Delete(context.Context, int64) error
}
type Service struct {
	Repo  Repository
	Cache Backend
	Group singleflight.Group
}

func Key(id int64) string { return fmt.Sprintf("catalog:v1:%d", id) }
func (s *Service) Get(ctx context.Context, id int64) (store.Card, error) {
	key := Key(id)
	if card, ok := s.Cache.Get(ctx, key); ok {
		return card, nil
	}
	// DoChan: kutuvchi bekor boʻlsa oʻzi ketadi. Toʻldirish hammaga umumiy, lekin 1 s bilan chegaralangan.
	result := s.Group.DoChan(key, func() (any, error) {
		fill, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		// Birinchi miss bilan guruhga kirish orasida boshqa yuklovchi toʻldirgan boʻlishi mumkin.
		if card, ok := s.Cache.Get(fill, key); ok {
			return card, nil
		}
		until := time.Now().Add(MaxAge)
		card, err := s.Repo.Card(fill, id)
		if err == nil {
			s.Cache.Put(fill, key, card, until)
		}
		return card, err
	})
	select {
	case <-ctx.Done():
		return store.Card{}, ctx.Err()
	case r := <-result:
		if r.Err != nil {
			return store.Card{}, r.Err
		}
		return r.Val.(store.Card), nil
	}
}

// Invalidate: DB allaqachon commit boʻlgan. DEL xatosi yozuvni bekor qilmaydi;
// log orqali koʻrinadi, TTL eskilikni cheklaydi. Kontekst bekor boʻlsa ham urinamiz.
func (s *Service) Invalidate(ctx context.Context, id int64) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := s.Cache.Del(cleanup, Key(id)); err != nil {
		slog.Warn("kesh oʻchirilmadi", "product_id", id, "err", err)
	}
}
func (s *Service) ChangePrice(ctx context.Context, id, price int64) error {
	if err := s.Repo.UpdatePrice(ctx, id, price); err != nil {
		return err
	}
	// TODO: narx commit boʻldi; shu mahsulot keshini bekor qiling (TASK.md).
	return nil
}
func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.Repo.Delete(ctx, id); err != nil {
		return err
	}
	s.Invalidate(ctx, id)
	return nil
}
