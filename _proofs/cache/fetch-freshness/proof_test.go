/*
Copyright 2026 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fetchfreshness

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache/cachetest"
)

// newStore returns an enabled store with a TTL that outlives the test.
func newStore(t *testing.T) cache.Store {
	t.Helper()

	return cachetest.NewStore(t)
}

var key = cache.Key{Scope: "s", Namespace: "n"}

func TestErrorsNotCached(t *testing.T) {
	store := newStore(t)

	var calls atomic.Int32

	fetch := func(context.Context) (int, error) {
		if calls.Add(1) == 1 {
			return 0, errors.New("boom")
		}

		return 1, nil
	}

	if _, err := cache.Fetch(t.Context(), store, key, fetch); err == nil {
		t.Fatal("want error")
	}

	if value, err := cache.Fetch(t.Context(), store, key, fetch); err != nil || value != 1 || calls.Load() != 2 {
		t.Fatalf("error was cached: value=%d err=%v calls=%d", value, err, calls.Load())
	}
}

func TestCancelledNotCached(t *testing.T) {
	store := newStore(t)
	ctx, cancel := context.WithCancel(t.Context())

	_, _ = cache.Fetch(ctx, store, key, func(context.Context) (int, error) {
		cancel()

		return 1, nil
	})

	if _, _, found := store.Get(key); found {
		t.Fatal("value obtained under a cancelled context was stored")
	}
}

func TestInvalidationWins(t *testing.T) {
	store := newStore(t)
	release := make(chan struct{})
	started := make(chan struct{})

	var calls atomic.Int32

	stale := make(chan int)

	go func() {
		value, _ := cache.Fetch(t.Context(), store, key, func(context.Context) (int, error) {
			calls.Add(1)
			close(started)
			<-release

			return 1, nil // pre-invalidation value
		})
		stale <- value
	}()

	<-started
	store.Invalidate(key.Scope, key.Namespace)

	// A Fetch starting after the invalidation must neither join the
	// in-flight call nor, once it completes, hit its value.
	fresh, err := cache.Fetch(t.Context(), store, key, func(context.Context) (int, error) {
		calls.Add(1)

		return 2, nil
	})
	if err != nil || fresh != 2 {
		t.Fatalf("joined the pre-invalidation flight: value=%d err=%v", fresh, err)
	}

	close(release)

	if <-stale != 1 {
		t.Fatal("leader did not get its own value")
	}

	// The leader's Set ran before it returned: it must have been rejected,
	// leaving the post-invalidation value in place.
	if value, _, found := store.Get(key); !found || value != 2 {
		t.Fatalf("cached value is %v (found=%v), want the post-invalidation 2", value, found)
	}

	if calls.Load() != 2 {
		t.Fatalf("calls=%d, want 2", calls.Load())
	}
}

func TestLeaderOnlyResponse(t *testing.T) {
	store := newStore(t)
	real := &http.Response{StatusCode: http.StatusTeapot, Body: http.NoBody}
	release := make(chan struct{})
	started := make(chan struct{})

	type result struct{ resp *http.Response }

	leader := make(chan result)

	go func() {
		_, resp, _ := cache.FetchWithResponse(t.Context(), store, key, func(context.Context) (int, *http.Response, error) {
			close(started)
			<-release

			return 1, real, nil
		})
		leader <- result{resp}
	}()

	<-started

	follower := make(chan result)

	go func() {
		_, resp, _ := cache.FetchWithResponse(t.Context(), store, key, func(context.Context) (int, *http.Response, error) {
			t.Error("follower fetched")

			return 0, nil, nil
		})
		follower <- result{resp}
	}()

	time.Sleep(50 * time.Millisecond) // let the follower join the flight
	close(release)

	if got := (<-leader).resp; got != real {
		t.Fatalf("leader got %v", got)
	}

	if got := (<-follower).resp; got == real || got == nil || got.StatusCode != http.StatusOK {
		t.Fatalf("follower got %v", got)
	}

	_, hit, _ := cache.FetchWithResponse(t.Context(), store, key, func(context.Context) (int, *http.Response, error) {
		t.Error("hit fetched")

		return 0, nil, nil
	})
	if hit == real || hit.StatusCode != http.StatusOK {
		t.Fatalf("hit got %v", hit)
	}
}
