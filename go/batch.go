import (
	"context"
	"errors"
	"time"
)

func batchWithTimeout(
	ctx context.Context,
	input <-chan int,
	size int,
	maxWait time.Duration,
) (<-chan []int, error) {
	if size <= 0 {
		return nil, errors.New("size must be positive")
	}

	if maxWait <= 0 {
		return nil, errors.New("maxWait must be positive")
	}
	
	output := make(chan []int)

	go func() {
		defer close(output)
		
		queue := []int{}
		timer := time.NewTimer(maxWait)
		timer.Stop()
		defer timer.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				emitBatch(ctx, output, queue)
				queue = []int{}
				timer.Stop()
			case value, ok := <-input:
				if !ok {
					emitBatch(ctx, output, queue)
					return
				}
				
				queue = append(queue, value)
				if len(queue) == 1 {
					timer.Reset(maxWait)
				}
				if len(queue) == size {
					emitBatch(ctx, output, queue)
					queue = []int{}
					timer.Stop()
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