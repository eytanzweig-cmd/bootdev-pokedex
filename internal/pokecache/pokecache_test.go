package pokecache

import (
	"testing"
	"time"
)

func TestPokeCache(t *testing.T) {
	testCache := NewCache(time.Hour)

	cases := []struct {
		key   string
		value []byte
		found bool
	}{
		{key: "test", value: []byte("test"), found: true},
		{key: "test2", found: false},
		{key: "update", value: []byte("new"), found: true},
	}

	testCache.Add("test", []byte("test"))
	testCache.Add("update", []byte("original"))
	testCache.Add("update", []byte("new"))

	for _, c := range cases {
		actual, found := testCache.Get(c.key)

		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if c.found && !found {
			t.Errorf("%s: key should be present but not found", c.key)
		}

		if !c.found && found {
			t.Errorf("%s: key should be missing but it was found", c.key)
		}

		if c.found && string(actual) != string(c.value) {
			t.Errorf("%s: wrong result - should be %s, is %s", c.key, string(c.value), string(actual))
			continue // error and continue here
		}
	}
}

func TestReap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		age   time.Duration
		found bool
	}{
		{name: "fresh", age: time.Second, found: true},
		{name: "expired", age: 10 * time.Second, found: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := NewCache(time.Hour)
			cache.Add("page", []byte("locations"))
			cache.reap(time.Now().Add(tc.age), 5*time.Second)
			_, ok := cache.Get("page")
			if ok != tc.found {
				t.Fatalf("Get after reaping = %v; want %v", ok, tc.found)
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	cache := NewCache(20 * time.Millisecond)
	cache.Add("page", []byte("locations"))
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := cache.Get("page"); !ok {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("expected the background loop to remove the expired entry")
}
