package main

import "testing"

func TestAllow(t *testing.T) {
	rl := New(10, 10)
	if !rl.Allow() {
		t.Error("expected first request to be allowed")
	}
}
