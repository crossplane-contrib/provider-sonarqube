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

package observationuntouched

import (
	"encoding/json"
	"slices"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"

	"github.com/crossplane/provider-sonarqube/apis"
	"github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
)

// TestDecodeThroughAlias reproduces the effect of the aliasing on a Group:
// decoding the API server's reply to the late-initialization Update into the
// object, as controller-runtime does, rewrites the in-memory spec with the
// previously stored status.
func TestDecodeThroughAlias(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := apis.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	group := &v1alpha1.Group{}
	group.SetGroupVersionKind(v1alpha1.GroupGroupVersionKind)
	group.Status.AtProvider.Permissions = []string{"admin", "scan"} // current observation
	iam.LateInitializeGroup(&group.Spec.ForProvider, &group.Status.AtProvider)

	// The reply: the spec just persisted, and the status stored by the
	// previous reconcile.
	reply := group.DeepCopy()
	reply.Status.AtProvider.Permissions = []string{"gateadmin", "profileadmin"}

	body, err := json.Marshal(reply)
	if err != nil {
		t.Fatal(err)
	}

	decoder := serializer.NewCodecFactory(scheme).UniversalDeserializer()
	if _, _, err := decoder.Decode(body, nil, group); err != nil {
		t.Fatal(err)
	}

	if got := *group.Spec.ForProvider.Permissions; !slices.Equal(got, []string{"admin", "scan"}) {
		t.Fatalf("in-memory spec permissions are %v after decoding, but %v was persisted", got, []string{"admin", "scan"})
	}
}
