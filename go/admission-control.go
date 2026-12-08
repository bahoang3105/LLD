import (
	"context"
	"errors"
	"sync"
)

var ErrBusy = errors.New("service busy")

type Gate struct {
	mu sync.Mutex
	limit int
}

func NewGate(limit int) (*Gate, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}
	g := &Gate{}
	g.limit = limit
	return g, nil
}

func (g *Gate) Do(
	ctx context.Context,
	work func(context.Context) error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	g.mu.Lock()
	if g.limit == 0 {
		g.mu.Unlock()
		return ErrBusy
	}

	g.limit--
	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		g.limit++
		g.mu.Unlock()
	}()

	return work(ctx)
}