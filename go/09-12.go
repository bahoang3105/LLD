package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type MapIndex struct {
	index int
	value int
}

func parallelMap(
	parent context.Context,
	nums []int,
	workers int,
	transform func(context.Context, int) (int, error),
) ([]int, error) {
	if workers <= 0 {
		return nil, errors.New("workers must be positive")
	}

	if err := parent.Err(); err != nil {
		return nil, err
	}

	if len(nums) == 0 {
		return []int{}, nil
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	var once sync.Once
	var firstErr error
	reportErr := func(err error) {
		if err != nil {
			once.Do(func() {
				firstErr = err
				cancel()
			})
		}
	}

	var wg sync.WaitGroup
	jobs := make(chan MapIndex)
	results := make([]int, len(nums))

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case mapValue, ok := <-jobs:
					if !ok {
						return
					}
					value, err := transform(ctx, mapValue.value)
					if err != nil {
						reportErr(err)
						return
					}
					results[mapValue.index] = value
				}
			}
		}()
	}

	sendLoop:
		for i, num := range nums {
			select {
			case <-ctx.Done():
				break sendLoop
			case jobs <- MapIndex{i, num}:
			}
		}

	close(jobs)
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	if err := parent.Err(); err != nil {
		return nil, err 
	}

	return results, nil
}

func main() {
	ctx := context.Background()
	transform := func(_ context.Context, val int) (int, error) {
		return val * 2, nil
	}
	output, err := parallelMap(ctx, []int{1,2,3,4,5,6,7,8,9}, 2, transform)
	fmt.Println(output, err)
}