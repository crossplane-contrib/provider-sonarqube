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

package storegeneration

import (
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache/cachetest"
)

// newStore returns an enabled store with a TTL that outlives the test.
func newStore(t *testing.T) cache.Store {
	t.Helper()

	return cachetest.NewStore(t)
}

func TestSequentialHistories(t *testing.T) {
	r := rand.New(rand.NewPCG(12, 12))
	scopes, namespaces := []string{"s1", "s2"}, []string{"n1", "n2"}

	for range 2000 {
		store := newStore(t)
		// pending maps a key to whether its bucket was invalidated since
		// its last Get, and holds the generation of that Get.
		type read struct {
			generation  uint64
			invalidated bool
		}

		pending := map[cache.Key]*read{}

		for range 50 {
			key := cache.Key{Scope: scopes[r.IntN(2)], Namespace: namespaces[r.IntN(2)], Params: []string{"", "p"}[r.IntN(2)]}

			switch r.IntN(3) {
			case 0:
				_, generation, _ := store.Get(key)
				pending[key] = &read{generation: generation}
			case 1:
				last, ok := pending[key]
				if !ok {
					continue
				}

				if stored := store.Set(key, 1, last.generation); stored == last.invalidated {
					t.Fatalf("Set(%v) stored=%v, invalidated since Get=%v", key, stored, last.invalidated)
				}
			case 2:
				for other, last := range pending {
					if other.Scope == key.Scope && other.Namespace == key.Namespace {
						last.invalidated = true
					}
				}

				store.Invalidate(key.Scope, key.Namespace)
			}
		}
	}
}

func TestConcurrentNoStaleValue(t *testing.T) {
	store := newStore(t)
	key := cache.Key{Scope: "s", Namespace: "n"}

	var (
		version atomic.Int64
		done    atomic.Bool
		wg      sync.WaitGroup
	)

	for range 8 {
		wg.Go(func() {
			for !done.Load() {
				_, generation, _ := store.Get(key)
				// The value is the version current when it was read.
				store.Set(key, version.Load(), generation)
			}
		})
	}

	for range 2000 {
		// Bump the version, then invalidate: every value read before the
		// bump carries an older version and must not survive.
		current := version.Add(1)
		store.Invalidate(key.Scope, key.Namespace)

		if value, _, found := store.Get(key); found && value.(int64) < current {
			t.Fatalf("stale value %d stored after invalidation of version %d", value, current)
		}
	}

	done.Store(true)
	wg.Wait()
}
