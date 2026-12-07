import (
	"context"
	"errors"
)

func batch(
	ctx context.Context,
	input <-chan int,
	size int,
) (<-chan []int, error) {
	output := make(chan []int)
	
	if size <= 0 {
		close(output)
		return output, errors.New("size must be positive")
	}

	if err := ctx.Err(); err != nil {
		close(output)
		return output, ctx.Err()
	}

	go func() {
		queue := []int{}
		defer close(output)

		for {
			select {
			case <-ctx.Done():
				return
			case value, ok := <-input:
				if !ok {
					emitBatch(ctx, output, queue)
					return
				}
				queue = append(queue, value)
				if len(queue) == size {
					emitBatch(ctx, output, queue)
					queue = []int{}
				}
			}
		}
	}()

	return output, nil
}

func emitBatch(ctx context.Context, ch chan<- []int, queue []int) {
	if len(queue) == 0 {
		return
	}

	select {
	case <-ctx.Done():
	case ch <- queue:
	}
}