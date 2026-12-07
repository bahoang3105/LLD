package main

import (
	"context"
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
}