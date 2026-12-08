package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

func frequencies(values []string) map[string]int {
	freq := make(map[string]int)

	for _, value := range values {
		freq[value]++
	}
	return freq
}

func unique(values []int) []int {
	added := make(map[int]bool)
	uniq := []int{}

	for _, value := range values {
		if added[value] {
			continue
		}
		uniq = append(uniq, value)
		added[value] = true
	}

	return uniq
}

type Campaign struct {
	ID string
	Budget int
}

func sortCampaigns(campaigns []Campaign) {
	sort.Slice(campaigns, func(i, j int) bool {
		if campaigns[i].Budget != campaigns[j].Budget {
			return campaigns[i].Budget > campaigns[j].Budget
		}
		return strings.Compare(campaigns[i].ID, campaigns[j].ID) < 0
	})
}

func lengthOfLongestSubstring(s string) int {
	last := make(map[byte]int)
	n, left, ans := len(s), 0, 0
	for right := 0; right < n; right++ {
		if prev, exists := last[s[right]]; exists {
			left = max(left, prev + 1)
		}
		last[s[right]] = right
		ans = max(ans, right - left + 1)
	}
	return ans
}

func mergeIntervals(intervals [][]int) [][]int {
	merged := [][]int{}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	for _, interval := range intervals {
		if len(merged) == 0 {
			merged = append(merged, interval)
			continue
		}

		last_index := len(merged) - 1
		last_interval := merged[last_index]

		if last_interval[1] < interval[0] {
			merged = append(merged, interval)
			continue
		}

		if last_interval[1] < interval[1] {
			last_interval[1] = interval[1]
		}
	}

	return merged
}

func processAll(
	parent context.Context,
	jobs []int,
	workers int,
	process func(context.Context, int) error,
) error {
	if workers <= 0 {
		return errors.New("workers must be positive")
	}

	if err := parent.Err(); err != nil {
		return parent.Err()
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	
	var once sync.Once
	var firstErr error
	reportError := func(err error) {
		once.Do(func() {
			firstErr = err
			cancel()
		})
	}

	var wg sync.WaitGroup
	ch := make(chan int)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-ch:
					if !ok {
						return
					}
					if err := process(ctx, value); err != nil {
						reportError(err)
						return 
					}
				}
			}
		}()
	}

	sendLoop:
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				break sendLoop
			case ch <- job:
			}
		}

	close(ch)
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}

	return parent.Err()
}

type Limiter struct {
	ch chan interface{}
}

func NewLimiter(limit int) (*Limiter, error) {
	if limit <= 0 {
		return &Limiter{}, errors.New("limit must be positive")
	}

	l := &Limiter{}
	l.ch = make(chan interface{}, limit)
	return l, nil
}

func (l *Limiter) Acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case l.ch <- nil:
		return nil
	}
}

func (l *Limiter) Release() {
	<-l.ch
}

func main() {
	campaigns := []Campaign{{"b", 100}, {"a", 100}, {"c", 200}}
	sortCampaigns(campaigns)
	fmt.Println(campaigns)
	fmt.Println(frequencies([]string{"a","a","b","a"}))
	fmt.Println(unique([]int{1,2,3,1,4,5,3}))
	fmt.Println(lengthOfLongestSubstring("abcabcbb"))
	fmt.Println(mergeIntervals([][]int{{1,3},{2,6},{8,10},{10,12}}))
	fmt.Println(subarraySum([]int{1,1,1}, 2))
	fmt.Println(subarraySum([]int{1,-1,0}, 0))
	fmt.Println(subarraySum([]int{0,0,0}, 0))
	fmt.Println(subarraySum([]int{}, 0))
}

func subarraySum(nums []int, k int) int {
	presum := make(map[int]int)
	presum[0] = 1
	cur, ans := 0, 0
	for _, num := range nums {
		cur += num
		ans += presum[cur - k]
		presum[cur]++
	}
	return ans
}
func reserve(
	ctx context.Context,
	db *sql.DB,
	productID int64,
	quantity int,
) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	result, err := db.ExecContext(ctx, `
		UPDATE inventory
		SET available = available - $1
		WHERE product_id = $2 and available >= $1
	`, quantity, productID)

	if err != nil {
		return fmt.Errorf("update inventory: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected: %w", err)
	}

	if rows == 0 {
		return errors.New("product not found or insufficient stock")
	}
	return nil
}

/**
SELECT campaign_id, occurred_at, event_type, cost
FROM events
WHERE campaign_id = $1
AND occurred_at >= $2
AND occurred_at < $3
ORDER BY occurred_at DESC, campaign_id DESC
LIMIT 50
**/

/**
Index: (campaign_id, occurred_at) so that we can find filter a specific campaign and range query by occurred_at quicklier
event_type alone would not help much because we don't filter on any specific event_type in this query
In case the query returning most of the table, the cost to do sequential scan is smaller than using index, so database chooses to scan the whole table and filter the matching rows.
**/

/**
1. 
- When redis unavailable, all service requests will go to postgresql
- postgresql will be overwhelming, and will not response to backend services
- backend services create more connections to database to serve client requests but fails because Postgresql has only 100 application connections for backend services while each of them tries to create 25 connections = 200 connections totally which twice the capacity
2.
- connection-pool: 10
- admission limits: 20
3.
during the incident, postgresql's application connections are all used, creating more replicas create more application connections, make them compete each other
4. 
- Database Cpu/Mem, by using connection-pool, and admission limits, the number of requests to database will be stable so it won't be overwhelming.
- Server Cpu/Mem, admission limits drops exceeded limit request immediately, result in stable server cpu/mem  
- no need to do anything, redis cache will be filled gradually, and service will consume data from redis instead of database
**/