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

package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestFetchVersion tests that a value is only served for the version it was
// cached with, and for its own lifetime rather than the TTL of the store.
func TestFetchVersion(t *testing.T) {
	t.Parallel()

	const lifetime = 10 * time.Minute

	clock := newFakeClock()
	store := newTestStore(time.Second, 10, clock)
	key := uniqueKey(t)
	fetch, calls := countingFetch("value", nil)

	steps := []struct {
		name      string
		before    func()
		version   string
		lifetime  time.Duration
		wantCalls int64
	}{
		{name: "Unsettled", version: "1", wantCalls: 1},
		{name: "UnsettledWasNotStored", version: "1", lifetime: lifetime, wantCalls: 2},
		{name: "Hit", version: "1", lifetime: lifetime, wantCalls: 2},
		{name: "HitAfterStoreTTL", before: func() { clock.Advance(time.Minute) }, version: "1", lifetime: lifetime, wantCalls: 2},
		{name: "OtherVersion", version: "2", lifetime: lifetime, wantCalls: 3},
		{name: "OtherVersionReplaced", version: "1", lifetime: lifetime, wantCalls: 4},
		{name: "Expired", before: func() { clock.Advance(lifetime + time.Second) }, version: "1", lifetime: lifetime, wantCalls: 5},
		{name: "Invalidated", before: func() { store.Invalidate(key.Scope, key.Namespace) }, version: "1", lifetime: lifetime, wantCalls: 6},
	}

	for _, step := range steps {
		if step.before != nil {
			step.before()
		}

		got, err := FetchVersion(context.Background(), store, key, step.version, step.lifetime, fetch)
		if err != nil || got != "value" {
			t.Fatalf("%s: FetchVersion() = %q, %v, want %q", step.name, got, err, "value")
		}

		if calls.Load() != step.wantCalls {
			t.Fatalf("%s: fetch called %d times, want %d", step.name, calls.Load(), step.wantCalls)
		}
	}

	if store.Len() != 1 {
		t.Errorf("Len() = %d, want 1 entry for every version", store.Len())
	}
}

// TestFetchVersionNotStored tests that errors, results of cancelled requests
// and results fetched before an invalidation are not cached.
func TestFetchVersionNotStored(t *testing.T) {
	t.Parallel()

	errFetch := errors.New("boom")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	store := newTestStore(time.Minute, 10, newFakeClock())

	cases := map[string]struct {
		ctx   context.Context
		fetch func(key Key) (string, error)
		want  error
	}{
		"Error":     {ctx: context.Background(), fetch: func(Key) (string, error) { return "", errFetch }, want: errFetch},
		"Cancelled": {ctx: cancelled, fetch: func(Key) (string, error) { return "value", nil }},
		"InvalidatedMeanwhile": {ctx: context.Background(), fetch: func(key Key) (string, error) {
			store.Invalidate(key.Scope, key.Namespace)

			return "value", nil
		}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			key := uniqueKey(t)

			_, err := FetchVersion(tc.ctx, store, key, "1", time.Minute, func(context.Context) (string, error) { return tc.fetch(key) })
			if !errors.Is(err, tc.want) {
				t.Errorf("FetchVersion() error = %v, want %v", err, tc.want)
			}

			if _, _, found := store.Get(key); found {
				t.Error("FetchVersion() cached the result")
			}
		})
	}
}

// TestFetchVersionDisabled tests that a no-op store always fetches.
func TestFetchVersionDisabled(t *testing.T) {
	t.Parallel()

	fetch, calls := countingFetch("value", nil)

	for range 2 {
		_, err := FetchVersion(context.Background(), NewNoopStore(), uniqueKey(t), "1", time.Minute, fetch)
		if err != nil {
			t.Fatalf("FetchVersion() error = %v", err)
		}
	}

	if calls.Load() != 2 {
		t.Errorf("fetch called %d times, want 2", calls.Load())
	}

	if NewNoopStore().SetFor(uniqueKey(t), "value", 0, time.Minute) {
		t.Error("SetFor() stored a value in a no-op store")
	}
}
