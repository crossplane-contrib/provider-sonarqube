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

package projectdefaultbranch

import (
	"testing"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
)

// minimal returns the smallest valid spec: only the required key.
func minimal(key string) *v1alpha1.ProjectParameters {
	return &v1alpha1.ProjectParameters{Key: key}
}

// TestCounterexample is a project whose main branch is not named "main",
// managed by a spec that does not set defaultBranch.
func TestCounterexample(t *testing.T) {
	observation := &v1alpha1.ProjectObservation{
		Key:           "k",
		DefaultBranch: "master",
		Branches:      map[string]v1alpha1.ProjectBranchObservation{"master": {IsMain: true}},
	}

	if !instance.IsProjectUpToDate(minimal("k"), observation) {
		t.Fatal("a spec without defaultBranch reports drift on the main branch name, which Update never acts on")
	}
}

// TestProof checks that a spec setting nothing but its key is up to date
// with any observation of that project without links or an ALM binding
// (unset links and almBinding are managed as "none", and Update deletes
// them).
func TestProof(t *testing.T) {
	proofkit.ForAll(t, 16, func(observation *v1alpha1.ProjectObservation) string {
		observation.Key = "k"
		observation.Links = nil
		observation.AlmBinding = nil

		if !instance.IsProjectUpToDate(minimal("k"), observation) {
			return "minimal spec reported outdated"
		}

		return ""
	})
}
