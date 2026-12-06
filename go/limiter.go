import (
	"context"
	"errors"
)

type Limiter struct {
	ch chan interface{}
}

func NewLimiter(limit int) (*Limiter, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}
	l := &Limiter{}
	l.ch = make(chan interface{}, limit)
	return l, nil
}

func (l *Limiter) Acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case l.ch <- nil:
		if err := ctx.Err(); err != nil {
			<-l.ch
			return err
		}
		return nil
	}
}

func (l *Limiter) Release() {
	<-l.ch
}