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

package aicodefixconfiguration

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

// newTestConfiguration returns an AICodeFixConfiguration enabling AI
// CodeFix for the given projects.
func newTestConfiguration(projects ...string) *v1alpha1.AICodeFixConfiguration {
	return &v1alpha1.AICodeFixConfiguration{
		ObjectMeta: metav1.ObjectMeta{Name: "ai-codefix", Namespace: "default", UID: types.UID("ai-codefix-uid")},
		Spec: v1alpha1.AICodeFixConfigurationSpec{
			ForProvider: v1alpha1.AICodeFixConfigurationParameters{
				Enablement:         v1alpha1.AICodeFixEnabledForSomeProjects,
				EnabledProjectKeys: projects,
			},
		},
	}
}

// enablementClient returns a client reporting the given enablement and
// recording the enablement it is sent.
func enablementClient(enablement string, projects []string, sent **sonar.FixSuggestionsSetEnablementOptions) *fake.MockFixSuggestionsClient {
	return &fake.MockFixSuggestionsClient{
		GetEnablementFn: func() (*sonar.FixSuggestionsFeatureEnablement, *http.Response, error) {
			return &sonar.FixSuggestionsFeatureEnablement{Enablement: enablement, EnabledProjectKeys: projects}, &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		},
		SetEnablementFn: func(opt *sonar.FixSuggestionsSetEnablementOptions) (*http.Response, error) {
			if sent != nil {
				*sent = opt
			}

			return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
		},
	}
}

// TestObserve tests observing the AI CodeFix enablement.
func TestObserve(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		client       *fake.MockFixSuggestionsClient
		deleting     bool
		wantExists   bool
		wantUpToDate bool
		wantErr      string
	}{
		"GetError": {
			client:  &fake.MockFixSuggestionsClient{},
			wantErr: errGetEnablement,
		},
		"UpToDate": {
			client:       enablementClient(v1alpha1.AICodeFixEnabledForSomeProjects, []string{"b", "a"}, nil),
			wantExists:   true,
			wantUpToDate: true,
		},
		"Drifted": {
			client:     enablementClient(v1alpha1.AICodeFixDisabled, nil, nil),
			wantExists: true,
		},
		"DeletingStillEnabled": {
			client:     enablementClient(v1alpha1.AICodeFixEnabledForAllProjects, nil, nil),
			deleting:   true,
			wantExists: true,
		},
		"DeletingDisabled": {
			client:   enablementClient(v1alpha1.AICodeFixDisabled, nil, nil),
			deleting: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mg := newTestConfiguration("a", "b")
			if tc.deleting {
				mg.SetDeletionTimestamp(new(metav1.Now()))
			}

			got, err := (&external{client: tc.client}).Observe(context.Background(), mg)
			controllertest.CheckError(t, "Observe", tc.wantErr, err)

			if got.ResourceExists != tc.wantExists || got.ResourceUpToDate != tc.wantUpToDate {
				t.Errorf("Observe() = exists %v, upToDate %v, want %v, %v", got.ResourceExists, got.ResourceUpToDate, tc.wantExists, tc.wantUpToDate)
			}
		})
	}
}

// TestCreateUpdateDelete tests the enablement sent by each write.
func TestCreateUpdateDelete(t *testing.T) {
	t.Parallel()

	want := &sonar.FixSuggestionsSetEnablementOptions{Enablement: v1alpha1.AICodeFixEnabledForSomeProjects, EnabledProjectKeys: []string{"a"}}

	var sent *sonar.FixSuggestionsSetEnablementOptions

	e := &external{client: enablementClient(v1alpha1.AICodeFixDisabled, nil, &sent)}

	_, err := e.Create(context.Background(), newTestConfiguration("a"))
	if err != nil || !reflect.DeepEqual(sent, want) {
		t.Errorf("Create() sent %+v, error %v, want %+v", sent, err, want)
	}

	sent = nil

	_, err = e.Update(context.Background(), newTestConfiguration("a"))
	if err != nil || !reflect.DeepEqual(sent, want) {
		t.Errorf("Update() sent %+v, error %v, want %+v", sent, err, want)
	}

	_, err = e.Delete(context.Background(), newTestConfiguration("a"))
	if err != nil || sent.Enablement != v1alpha1.AICodeFixDisabled || sent.EnabledProjectKeys != nil {
		t.Errorf("Delete() sent %+v, error %v, want DISABLED", sent, err)
	}
}

// TestWriteErrors tests that write failures are wrapped.
func TestWriteErrors(t *testing.T) {
	t.Parallel()

	e := &external{client: &fake.MockFixSuggestionsClient{
		SetEnablementFn: func(*sonar.FixSuggestionsSetEnablementOptions) (*http.Response, error) {
			return nil, errors.New("boom")
		},
	}}

	_, err := e.Create(context.Background(), newTestConfiguration())
	controllertest.CheckError(t, "Create", errSetEnablement, err)

	_, err = e.Update(context.Background(), newTestConfiguration())
	controllertest.CheckError(t, "Update", errSetEnablement, err)

	_, err = e.Delete(context.Background(), newTestConfiguration())
	controllertest.CheckError(t, "Delete", errDisable, err)

	err = e.Disconnect(context.Background())
	if err != nil {
		t.Errorf("Disconnect() error = %v", err)
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
