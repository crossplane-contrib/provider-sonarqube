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

package setdeltaconvergence

import (
	"maps"
	"testing"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

func TestProof(t *testing.T) {
	proofkit.ForAll2(t, 4, func(desired, observed *[]string) string {
		add := helpers.StringSetDifference(*desired, *observed)
		remove := helpers.StringSetDifference(*observed, *desired)

		state := helpers.NewStringSetFromSlice(*observed)
		for _, value := range add {
			state[value] = struct{}{}
		}

		for _, value := range remove {
			delete(state, value)
		}

		removed := helpers.NewStringSetFromSlice(remove)
		for _, value := range add {
			if _, found := removed[value]; found {
				return "add and remove overlap"
			}
		}

		if !maps.Equal(state, helpers.NewStringSetFromSlice(*desired)) {
			return "delta does not converge"
		}

		if (len(add) == 0 && len(remove) == 0) != helpers.AreStringSlicesEqualDeDuped(*desired, *observed) {
			return "empty delta does not match up-to-date"
		}

		return ""
	})
}
