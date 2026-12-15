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

package stringsetequality

import (
	"maps"
	"testing"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

func TestProof(t *testing.T) {
	proofkit.ForAll2(t, 2, func(a, b *[]string) string {
		want := maps.Equal(helpers.NewStringSetFromSlice(*a), helpers.NewStringSetFromSlice(*b))
		if helpers.AreStringSlicesEqualDeDuped(*a, *b) != want {
			return "differs from set equality"
		}

		return ""
	})
}
