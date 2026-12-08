/**
Project

Situation
Our cloud provider reported that excessive requests from our service were slowing its service and affecting other customers. A routing controller in one of top affected clusters was issuing roughly 30,000 updates per day. Our on-call engineer suspected the synthetic tests I owned.

Task
Although I was not on call, I volunteered to investigate. I took responsibility for identifying the cause, restoring normal request volume, and delivering a permanent fix.

Action
I initially disabled the synthetic tests, but request volume was still high.

I then used the affected subscriptions supplied by the provider to trace request logs, parameters, and responses. I looked for when the behavior started and what the repeated requests had in common, then examined code changes around that time.

I identified a suspicious change and reproduced a reconciliation defect involving empty endpoint lists. The controller treated nil and an empty list as different representations of the same state, repeatedly detecting a difference and issuing unnecessary updates.

Within about a day, I identified the cause and mitigated it by reverting our service to its last known good version. I then implemented a permanent fix that normalized the empty-state handling. I added a regression test covering the reproduction and checking that it made only the expected single cloud-API call, obtained peer review, and deployed the fix behind a feature flag the following day. I also re-enabled the synthetic tests after ruling them out as the root cause.

Result
Updates on the affected cluster fell from approximately 30,000 to 100 per day. I checked our metrics and asked the cloud provider to verify recovery independently; its dashboard confirmed the reduced request volume.

**/

package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
)

func parallelSum(
	parent context.Context,
	nums []int,
	workers int,
	compute func(context.Context, int) (int, error),
) (int, error) {
	if workers <= 0 {
		return 0, errors.New("workers must be positive")
	}

	if len(nums) == 0 {
		return 0, parent.Err()
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	var sum int64
	var once sync.Once
	var firstErr error
	var wg sync.WaitGroup
	jobs := make(chan int)

	reportErr := func(err error) {
		if err != nil {
			once.Do(func() {
				firstErr = err
				cancel()
			})
		}
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-jobs:
					if !ok {
						return
					}
					result, err := compute(ctx, value)
					if err != nil {
						reportErr(err)
						return
					}

					atomic.AddInt64(&sum, int64(result))
				}
			}
		}()
	}

	sendLoop:
		for _, num := range nums {
			select {
			case <-ctx.Done():
				break sendLoop
			case jobs <- num:
			}
		}
	
	close(jobs)
	wg.Wait()

	if firstErr != nil {
		return 0, firstErr
	}

	if err := parent.Err(); err != nil {
		return 0, err
	}

	return int(sum), nil
}

func longestConsecutive(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	seen := make(map[int]bool)
	for _, num := range nums {
		seen[num] = true
	}

	result := 0
	for num := range seen {
		if seen[num - 1] {
			continue
		}

		cur := num
		for seen[cur + 1] {
			cur++
		}

		result = max(result, cur - num + 1)
	}
	return result
}

func productExceptSelf(nums []int) []int {
	n := len(nums)
	product := 1

	result := make([]int, n)

	for i := n - 1; i > -1; i-- {
		product *= nums[i]
		result[i] = product
	}

	product = 1
	for i := 0; i < n; i++ {
		result[i] = product
		if i < n - 1 {
			result[i] *= result[i + 1]
		}
		product *= nums[i]
	}

	return result
}

func minSubArrayLen(target int, nums[]int) int {
	result := math.MaxInt
	left, right := 0, 0
	cur := 0
	for right = 0; right < len(nums); right++ {
		cur += nums[right]

		for cur >= target {
			result = min(result, right - left + 1)
			cur -= nums[left]
			left++
		}
	}

	if result == math.MaxInt {
		return 0
	}

	return result
}

/**
A.

CREATE TABLE orders (
    id         bigint PRIMARY KEY,
    tenant_id  bigint NOT NULL,
    created_at timestamptz NOT NULL,
    status     text NOT NULL,
    total      numeric(12,2) NOT NULL
);

SELECT id, created_at, total
FROM orders
WHERE tenant_id = $1
AND status = 'paid'
AND created_at >= $2
AND created_at < $3
ORDER BY created_at DESC, id DESC
LIMIT 20

Index: (tenant_id, status, created_at DESC)

B.

UPDATE inventory
SET available = available - $1
WHERE product_id = $2 AND available >= $1;

We can depend on affected rows to know if request success or failire, if rows == 1 => success, if rows == 0 => failure (product not found or insufficient balance)

UPDATE in Postgresql is atomic, postgresql will lock that row, only on update is performed at a time. Two requests each reserve 4 units from stock 5 results in one succeeds and one fails

If reservation must also create an order, with both operations succeeding or neither succeding, I would use transaction, when both succeed, commit the transaction otherwise rollback.


C.

- the analyzer are not sure how many rows are matching
- there is no index can be used for that query, result in scaning the whole table
- two changes:
	- if possible, add indexes so that it can query on a smaller dataset
	- if adding indexes is impossible, increase mem so that sort can be done in mem
- the query latency reduction, the matching rows match the returns row

**/

func main() {
	fmt.Println(longestConsecutive([]int{1,2,3,2,3,100,101,102,103}))
	fmt.Println(productExceptSelf([]int{1,2,3,4,5,0}))
	fmt.Println(productExceptSelf([]int{1,2,3,0,0,0}))
	fmt.Println(minSubArrayLen(10, []int{1,2,3,4,9}))
	fmt.Println(minSubArrayLen(20, []int{1,2,3,4,9}))
}

