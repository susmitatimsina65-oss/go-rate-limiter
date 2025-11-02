package main

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	tokens   float64
	max      float64
	rate     float64
	lastTime time.Time
}

func New(rate, max float64) *RateLimiter {
	return &RateLimiter{tokens: max, max: max, rate: rate, lastTime: time.Now()}
}

func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(r.lastTime).Seconds()
	r.tokens = min(r.max, r.tokens+elapsed*r.rate)
	r.lastTime = now
	if r.tokens >= 1 {
		r.tokens--
		return true
	}
	return false
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func main() {
	rl := New(2, 5)
	for i := 0; i < 10; i++ {
		if rl.Allow() {
			fmt.Printf("Request %d: allowed\n", i+1)
		} else {
			fmt.Printf("Request %d: rate limited\n", i+1)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (r *RateLimiter) Wait() {
	for !r.Allow() {
		time.Sleep(10 * time.Millisecond)
	}
}
