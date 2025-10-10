package utils

import "sync"

var blacklistedTokens = make(map[string]bool)
var mu sync.Mutex

func AddToBlacklist(token string) {
	mu.Lock()
	defer mu.Unlock()
	blacklistedTokens[token] = true
}

func IsBlacklisted(token string) bool {
	mu.Lock()
	defer mu.Unlock()
	return blacklistedTokens[token]
}
