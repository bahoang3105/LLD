import (
	"context"
	"sync"
)

func merge(ctx context.Context, inputs ...<-chan int) <-chan int {
	output := make(chan int)
	if len(inputs) == 0 {
		close(output)
		return output
	}
	
	var wg sync.WaitGroup

	for _, input := range inputs {
		wg.Add(1)
		go func(input <-chan int) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-input:
					if !ok {
						return
					}

					select {
					case <-ctx.Done():
						return
					case output <- value:
					}
				}
			}
		}(input)
	}

	go func() {
		wg.Wait()
		close(output)
	}()

	return output
}