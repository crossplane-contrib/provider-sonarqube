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

package stringsetdifference

import (
	"maps"
	"slices"
	"testing"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

func TestProof(t *testing.T) {
	proofkit.ForAll2(t, 3, func(from, exclude *[]string) string {
		got := helpers.StringSetDifference(*from, *exclude)

		want := helpers.NewStringSetFromSlice(*from)
		for _, value := range *exclude {
			delete(want, value)
		}

		switch {
		case !maps.Equal(helpers.NewStringSetFromSlice(got), want):
			return "wrong elements"
		case len(helpers.NewStringSetFromSlice(got)) != len(got):
			return "duplicates"
		case !slices.IsSorted(got):
			return "not sorted"
		}

		return ""
	})
}
