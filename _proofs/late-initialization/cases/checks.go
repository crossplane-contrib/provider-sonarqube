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

package cases

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
)

// Checker runs the late-initialization checks of a Case.
type Checker interface {
	Case
	// CheckDetection checks that Observe reports every non-empty change
	// LateInitialize makes to the spec.
	CheckDetection(t *testing.T)
	// CheckIdempotence checks that a second LateInitialize changes nothing.
	CheckIdempotence(t *testing.T)
	// CheckPreservesUpToDate checks that LateInitialize never turns an
	// up-to-date resource into an outdated one.
	CheckPreservesUpToDate(t *testing.T)
	// CheckFillsOnlyUnset checks that LateInitialize only fills unset
	// fields, besides the documented Overwrites.
	CheckFillsOnlyUnset(t *testing.T)
	// CheckObservationUntouched checks that LateInitialize neither changes
	// the observation nor leaves the spec sharing memory with it.
	CheckObservationUntouched(t *testing.T)
}

// seed is the seed of every check, so that counterexamples reproduce.
const seed = 20261214

// CheckDetection implements Checker.
func (r Resource[S, O]) CheckDetection(t *testing.T) {
	proofkit.ForAll2(t, seed, func(spec *S, observation *O) string {
		before := proofkit.DeepCopy(spec)
		r.LateInitialize(spec, observation)

		changed := !reflect.DeepEqual(proofkit.NormalizeEmpty(before), proofkit.NormalizeEmpty(spec))
		if changed && !r.Detect(before, spec) {
			return fmt.Sprintf("LateInitialize changed the spec to %#v but Observe reports ResourceLateInitialized=false, so the change is never persisted", spec)
		}

		return ""
	})
}

// CheckIdempotence implements Checker.
func (r Resource[S, O]) CheckIdempotence(t *testing.T) {
	proofkit.ForAll2(t, seed, func(spec *S, observation *O) string {
		r.LateInitialize(spec, observation)
		once := proofkit.DeepCopy(spec)
		r.LateInitialize(spec, observation)

		if !reflect.DeepEqual(once, spec) {
			return fmt.Sprintf("second LateInitialize changed %#v into %#v", once, spec)
		}

		return ""
	})
}

// CheckPreservesUpToDate implements Checker.
func (r Resource[S, O]) CheckPreservesUpToDate(t *testing.T) {
	if r.UpToDate == nil {
		t.Skip("up-to-date check depends on more than the spec and the observation")
	}

	proofkit.ForAll2(t, seed, func(spec *S, observation *O) string {
		if !r.UpToDate(proofkit.DeepCopy(spec), proofkit.DeepCopy(observation)) {
			return ""
		}

		r.LateInitialize(spec, observation)

		if !r.UpToDate(spec, observation) {
			return fmt.Sprintf("up to date before LateInitialize, outdated after it: %#v", spec)
		}

		return ""
	})
}

// CheckFillsOnlyUnset implements Checker.
func (r Resource[S, O]) CheckFillsOnlyUnset(t *testing.T) {
	proofkit.ForAll2(t, seed, func(spec *S, observation *O) string {
		before := proofkit.DeepCopy(spec)
		r.LateInitialize(spec, observation)

		for _, path := range proofkit.OverwrittenPaths(before, spec) {
			if !slices.Contains(r.Overwrites, path) {
				return fmt.Sprintf("LateInitialize overwrote the set field %s: %#v -> %#v", path, before, spec)
			}
		}

		return ""
	})
}

// CheckObservationUntouched implements Checker.
func (r Resource[S, O]) CheckObservationUntouched(t *testing.T) {
	proofkit.ForAll2(t, seed, func(spec *S, observation *O) string {
		observed := proofkit.DeepCopy(observation)
		r.LateInitialize(spec, observation)

		if !reflect.DeepEqual(observed, observation) {
			return fmt.Sprintf("LateInitialize changed the observation from %#v to %#v", observed, observation)
		}

		if shared := proofkit.SharedMemory(spec, observation); shared != "" {
			return "the late-initialized spec shares memory with the observation: " + shared
		}

		return ""
	})
}

// Checkers returns All as Checkers.
func Checkers() []Checker {
	all := All()
	checkers := make([]Checker, len(all))

	for i, c := range all {
		checkers[i] = c.(Checker)
	}

	return checkers
}
