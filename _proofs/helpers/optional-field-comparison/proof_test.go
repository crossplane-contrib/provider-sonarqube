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

package optionalfieldcomparison

import (
	"maps"
	"slices"
	"testing"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

func TestWildcard(t *testing.T) {
	proofkit.ForAll2(t, 5, func(ptr **string, val *string) string {
		want := *ptr == nil || **ptr == *val
		if helpers.IsComparablePtrEqualComparable(*ptr, *val) != want {
			return "scalar"
		}

		return ""
	})
	proofkit.ForAll2(t, 6, func(ptr **[]string, val *[]string) string {
		want := *ptr == nil || slices.Equal(**ptr, *val)
		if helpers.IsComparableSlicePtrEqualComparableSlice(*ptr, *val) != want {
			return "slice"
		}

		return ""
	})
	proofkit.ForAll2(t, 7, func(ptr **map[string]string, val *map[string]string) string {
		want := *ptr == nil || maps.Equal(**ptr, *val)
		if helpers.IsComparableMapPtrEqualComparableMap(*ptr, *val) != want {
			return "map"
		}

		return ""
	})
}

func TestEquivalence(t *testing.T) {
	type triple struct{ P, Q, R *string }

	eq := helpers.IsComparablePtrEqualComparablePtr[string]

	proofkit.ForAll(t, 8, func(v *triple) string {
		switch {
		case !eq(v.P, v.P):
			return "not reflexive"
		case eq(v.P, v.Q) != eq(v.Q, v.P):
			return "not symmetric"
		case eq(v.P, v.Q) && eq(v.Q, v.R) && !eq(v.P, v.R):
			return "not transitive"
		case (v.P == nil) != (v.Q == nil) && eq(v.P, v.Q):
			return "nil equals non-nil"
		}

		return ""
	})
}
