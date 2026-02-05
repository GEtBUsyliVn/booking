package worker

import (
	"context"
	"time"

	bookM "github.com/GEtBUsyliVn/booking/internal/model/booking"
	"github.com/GEtBUsyliVn/booking/internal/repository"
	"go.uber.org/zap"
)

type Worker struct {
	repo repository.Repository
	l    *zap.Logger
}

func NewWorker(l *zap.Logger, repo repository.Repository) *Worker {
	return &Worker{
		l:    l,
		repo: repo,
	}
}

func (w *Worker) Work(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	w.l.Info("worker started")
	for {
		select {
		case <-ticker.C:
			w.l.Info("got tick from ticker")
			w.ChangeBookingStatus(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (w *Worker) ChangeBookingStatus(ctx context.Context) {
	f := &bookM.BookingFilter{
		StartTime: time.Now().Add(-1 * time.Hour),
		EndTime:   time.Now().Add(time.Second * 5),
	}
	bookings, err := w.repo.BookingList(ctx, f)
	if err != nil {
		w.l.Error("get booking list", zap.Error(err))
		return
	}

	w.l.Info("got booking list", zap.Any("list", bookings))

	for _, b := range bookings {
		if b.Status == "active" && !time.Now().Before(b.EndTime) { // now >= end
			w.l.Info("got expired booking", zap.Any("booking", b))
			b.Status = "completed"
			if err := w.repo.UpdateBooking(ctx, b); err != nil {
				w.l.Error("update booking status", zap.Error(err))
			}
			continue
		}

		if b.Status == "pending" && !time.Now().Before(b.StartTime) { // now >= start
			w.l.Info("got started booking", zap.Any("booking", b))
			b.Status = "active"
			if err := w.repo.UpdateBooking(ctx, b); err != nil {
				w.l.Error("update booking status", zap.Error(err))
			}
		}
	}
}
