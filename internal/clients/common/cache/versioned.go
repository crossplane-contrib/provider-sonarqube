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
	"time"
)

// versioned is a cached value along with the version it was fetched at.
type versioned[T any] struct {
	// version identifies the state of the dataset the value reflects.
	version string
	// value is the cached value.
	value T
}

// FetchVersion returns the value cached under key in store if it was cached
// with the same version, or calls fetch to obtain it and caches the result
// for lifetime, replacing the one of any other version.
//
// The caller must read version from SonarQube before every call. A lifetime
// of 0 or less reads the cache without storing the result, for a version
// that may still designate several states of the dataset.
//
// Errors are never cached, and neither are results obtained while ctx was
// cancelled. With a no-op store, FetchVersion simply calls fetch. The
// returned value is shared with other callers and must be treated as
// read-only, see the package documentation.
func FetchVersion[T any](ctx context.Context, store Store, key Key, version string, lifetime time.Duration, fetch func(context.Context) (T, error)) (T, error) {
	if !IsEnabled(store) {
		return fetch(ctx)
	}

	cached, generation, _ := store.Get(key)
	if entry, ok := cached.(versioned[T]); ok && entry.version == version {
		requestsTotal.WithLabelValues(key.Namespace, resultHit).Inc()

		return entry.value, nil
	}

	requestsTotal.WithLabelValues(key.Namespace, resultMiss).Inc()

	value, err := fetch(ctx)
	if err == nil && ctx.Err() == nil && lifetime > 0 {
		store.SetFor(key, versioned[T]{version: version, value: value}, generation, lifetime)
	}

	return value, err
}
