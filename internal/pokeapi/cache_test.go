package pokeapi

import (
	"fmt"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cases := []struct {
		key string
		val []byte
	}{
		{
			"https://example.com",
			[]byte("hello world"),
		},
		{
			"https://example.com/further",
			[]byte("hello world further"),
		},
	}

	const validInterval = 5 * time.Second

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(validInterval)
			cache.Add(c.key, c.val)
			entry, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected cache key to be present: %s", c.key)
				return
			}
			if string(entry.Val) != string(c.val) {
				t.Errorf("expected cache val: %v to be equal: %v", entry.Val, c.val)
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const validInterval = 5 * time.Millisecond
	const waitTime = validInterval + 5*time.Millisecond

	cache := NewCache(validInterval)
	key := "https://example.com"
	val := []byte("hello world")
	cache.Add(key, val)

	_, ok := cache.Get(key)
	if !ok {
		t.Errorf("expected cache key to be present: %s", key)
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get(key)
	if ok {
		t.Errorf("expected cache key not to be present: %s", key)
		return
	}
}
