package random

import (
	"math/rand"
	"sync"
	"time"
)

const let = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

var (
	rnd = rand.New(rand.NewSource(time.Now().UnixNano()))
	mu  sync.Mutex
)

func NewRandomString(n int) string {
	b := make([]byte, n)
	mu.Lock()
	for i := range b {
		b[i] = let[rnd.Intn(len(let))]
	}
	mu.Unlock()
	return string(b)
}
