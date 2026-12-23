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

package application

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

// Unlike many Kubernetes projects Crossplane does not use third party testing
// libraries, per the common Go test review comments. Crossplane encourages the
// use of table driven unit tests. The tests of the crossplane-runtime project
// are representative of the testing style Crossplane encourages.
//
// https://github.com/golang/go/wiki/TestComments
// https://github.com/crossplane/crossplane/blob/master/CONTRIBUTING.md#contributing-code

const (
	// testApplicationKey is the application key used across tests.
	testApplicationKey = "my-application"
	// testApplicationName is the application name used across tests.
	testApplicationName = "My Application"
)

// errBoom is a generic test error.
var errBoom = errors.New("boom")

// newApplication builds an Application resource with the given member
// projects, branches and optional external name.
func newApplication(externalName string, projects []string, branches ...v1alpha1.ApplicationBranchParameters) *v1alpha1.Application {
	app := &v1alpha1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "test-application"},
		Spec: v1alpha1.ApplicationSpec{
			ForProvider: v1alpha1.ApplicationParameters{
				Key:        testApplicationKey,
				Name:       testApplicationName,
				Visibility: "public",
				Projects:   projects,
				Branches:   branches,
			},
		},
	}
	if externalName != "" {
		meta.SetExternalName(app, externalName)
	}

	return app
}

// newBranch builds an ApplicationBranchParameters from alternating project
// key / project branch pairs.
func newBranch(name string, projectBranchPairs ...string) v1alpha1.ApplicationBranchParameters {
	branch := v1alpha1.ApplicationBranchParameters{Name: name}
	for i := 0; i+1 < len(projectBranchPairs); i += 2 {
		branch.Projects = append(branch.Projects, v1alpha1.ApplicationBranchProjectParameters{
			Project: projectBranchPairs[i],
			Branch:  projectBranchPairs[i+1],
		})
	}

	return branch
}

// newBranchObservation builds an ApplicationBranchObservation from
// alternating project key / project branch pairs.
func newBranchObservation(name string, isMain bool, projectBranchPairs ...string) v1alpha1.ApplicationBranchObservation {
	branch := v1alpha1.ApplicationBranchObservation{Name: name, IsMain: isMain}
	for i := 0; i+1 < len(projectBranchPairs); i += 2 {
		branch.Projects = append(branch.Projects, v1alpha1.ApplicationBranchProjectObservation{
			Project: projectBranchPairs[i],
			Branch:  projectBranchPairs[i+1],
		})
	}

	return branch
}

// TestObserve tests the Observe method.
func TestObserve(t *testing.T) {
	t.Parallel()

	// showApplication returns an application with two member projects, a
	// main branch and a "release" branch.
	showApplication := func(opt *sonar.ApplicationsShowOptions) (*sonar.ApplicationsShow, *http.Response, error) {
		if opt.Branch == "release" {
			return &sonar.ApplicationsShow{Application: sonar.ApplicationDetails{
				Key: testApplicationKey,
				Projects: []sonar.ApplicationProject{
					{Key: "proj-a", Branch: "release-a"},
					{Key: "proj-b", Branch: "main", IsMain: true},
				},
			}}, controllertest.Response(http.StatusOK), nil
		}

		return &sonar.ApplicationsShow{Application: sonar.ApplicationDetails{
			Key:        testApplicationKey,
			Name:       testApplicationName,
			Visibility: "public",
			Projects: []sonar.ApplicationProject{
				{Key: "proj-a", Branch: "main", IsMain: true},
				{Key: "proj-b", Branch: "main", IsMain: true},
			},
			Branches: []sonar.ApplicationBranch{{Name: "main", IsMain: true}, {Name: "release"}},
		}}, controllertest.Response(http.StatusOK), nil
	}

	cases := map[string]struct {
		client *fake.MockApplicationsClient
		mg     *v1alpha1.Application
		want   managed.ExternalObservation
		err    error
	}{
		"EmptyExternalNameReturnsNotExists": {
			client: &fake.MockApplicationsClient{},
			mg:     newApplication("", nil),
			want:   managed.ExternalObservation{ResourceExists: false},
		},
		"ShowNotFoundReturnsNotExists": {
			client: &fake.MockApplicationsClient{
				ShowFn: func(_ *sonar.ApplicationsShowOptions) (*sonar.ApplicationsShow, *http.Response, error) {
					return nil, controllertest.Response(http.StatusNotFound), errBoom
				},
			},
			mg:   newApplication(testApplicationKey, nil),
			want: managed.ExternalObservation{ResourceExists: false},
		},
		"ShowNilResultReturnsNotExists": {
			client: &fake.MockApplicationsClient{
				ShowFn: func(_ *sonar.ApplicationsShowOptions) (*sonar.ApplicationsShow, *http.Response, error) {
					return nil, controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   newApplication(testApplicationKey, nil),
			want: managed.ExternalObservation{ResourceExists: false},
		},
		"ShowAPIError": {
			client: &fake.MockApplicationsClient{
				ShowFn: func(_ *sonar.ApplicationsShowOptions) (*sonar.ApplicationsShow, *http.Response, error) {
					return nil, controllertest.Response(http.StatusOK), errBoom
				},
			},
			mg:  newApplication(testApplicationKey, nil),
			err: errors.Wrap(errBoom, errObserveApplication),
		},
		"ShowBranchAPIError": {
			client: &fake.MockApplicationsClient{
				ShowFn: func(opt *sonar.ApplicationsShowOptions) (*sonar.ApplicationsShow, *http.Response, error) {
					if opt.Branch != "" {
						return nil, controllertest.Response(http.StatusOK), errBoom
					}

					return showApplication(opt)
				},
			},
			mg:  newApplication(testApplicationKey, nil),
			err: errors.Wrapf(errBoom, errObserveApplicationBranch, "release"),
		},
		"ExistsAndUpToDate": {
			client: &fake.MockApplicationsClient{ShowFn: showApplication},
			mg:     newApplication(testApplicationKey, []string{"proj-a", "proj-b"}, newBranch("release", "proj-a", "release-a", "proj-b", "main")),
			want: managed.ExternalObservation{
				ResourceExists:    true,
				ResourceUpToDate:  true,
				ConnectionDetails: managed.ConnectionDetails{},
			},
		},
		"BranchExtraProject": {
			client: &fake.MockApplicationsClient{ShowFn: showApplication},
			mg:     newApplication(testApplicationKey, []string{"proj-a", "proj-b"}, newBranch("release", "proj-a", "release-a")),
			want: managed.ExternalObservation{
				ResourceExists:    true,
				ResourceUpToDate:  false,
				ConnectionDetails: managed.ConnectionDetails{},
			},
		},
		"ProjectsDrift": {
			client: &fake.MockApplicationsClient{ShowFn: showApplication},
			mg:     newApplication(testApplicationKey, []string{"proj-a"}, newBranch("release", "proj-a", "release-a")),
			want: managed.ExternalObservation{
				ResourceExists:    true,
				ResourceUpToDate:  false,
				ConnectionDetails: managed.ConnectionDetails{},
			},
		},
		"BranchDrift": {
			client: &fake.MockApplicationsClient{ShowFn: showApplication},
			mg:     newApplication(testApplicationKey, []string{"proj-a", "proj-b"}, newBranch("release", "proj-a", "other")),
			want: managed.ExternalObservation{
				ResourceExists:    true,
				ResourceUpToDate:  false,
				ConnectionDetails: managed.ConnectionDetails{},
			},
		},
		"UnwantedBranch": {
			client: &fake.MockApplicationsClient{ShowFn: showApplication},
			mg:     newApplication(testApplicationKey, []string{"proj-a", "proj-b"}),
			want: managed.ExternalObservation{
				ResourceExists:    true,
				ResourceUpToDate:  false,
				ConnectionDetails: managed.ConnectionDetails{},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Observe(context.Background(), tc.mg)

			if diff := cmp.Diff(tc.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Observe() error -want +got:\n%s", diff)
			}

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Observe() observation -want +got:\n%s", diff)
			}
		})
	}
}

// TestObservePopulatesStatus verifies Observe records the observed state,
// including the per-branch project branches, in the status.
func TestObservePopulatesStatus(t *testing.T) {
	t.Parallel()

	client := &fake.MockApplicationsClient{
		ShowFn: func(opt *sonar.ApplicationsShowOptions) (*sonar.ApplicationsShow, *http.Response, error) {
			if opt.Branch == "release" {
				return &sonar.ApplicationsShow{Application: sonar.ApplicationDetails{
					Projects: []sonar.ApplicationProject{{Key: "proj-a", Branch: "release-a"}},
				}}, controllertest.Response(http.StatusOK), nil
			}

			return &sonar.ApplicationsShow{Application: sonar.ApplicationDetails{
				Key:      testApplicationKey,
				Name:     testApplicationName,
				Projects: []sonar.ApplicationProject{{Key: "proj-a", Branch: "main", IsMain: true}},
				Branches: []sonar.ApplicationBranch{{Name: "main", IsMain: true}, {Name: "release"}},
			}}, controllertest.Response(http.StatusOK), nil
		},
	}

	app := newApplication(testApplicationKey, nil)

	_, err := (&external{client: client}).Observe(context.Background(), app)
	if err != nil {
		t.Fatalf("Observe() unexpected error: %v", err)
	}

	want := v1alpha1.ApplicationObservation{
		Key:      testApplicationKey,
		Name:     testApplicationName,
		Projects: []string{"proj-a"},
		Branches: []v1alpha1.ApplicationBranchObservation{
			{Name: "main", IsMain: true, Projects: []v1alpha1.ApplicationBranchProjectObservation{{Project: "proj-a", Branch: "main", IsMain: true}}},
			newBranchObservation("release", false, "proj-a", "release-a"),
		},
	}

	if diff := cmp.Diff(want, app.Status.AtProvider); diff != "" {
		t.Errorf("Observe() status -want +got:\n%s", diff)
	}

	if app.GetCondition(xpv1.TypeReady).Reason != xpv1.Available().Reason {
		t.Errorf("Observe() expected Available condition")
	}
}

// TestCreate tests the Create method.
func TestCreate(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		client           *fake.MockApplicationsClient
		mg               *v1alpha1.Application
		err              error
		wantExternalName string
	}{
		"CreateAPIError": {
			client: &fake.MockApplicationsClient{
				CreateFn: func(_ *sonar.ApplicationsCreateOptions) (*sonar.ApplicationsCreate, *http.Response, error) {
					return nil, nil, errBoom
				},
			},
			mg:  newApplication("", nil),
			err: errors.Wrap(errBoom, errCreateApplication),
		},
		"Success": {
			client: &fake.MockApplicationsClient{
				CreateFn: func(opt *sonar.ApplicationsCreateOptions) (*sonar.ApplicationsCreate, *http.Response, error) {
					if opt.Key != testApplicationKey || opt.Name != testApplicationName || opt.Visibility != "public" {
						return nil, nil, errors.Errorf("unexpected create options: %+v", opt)
					}

					return &sonar.ApplicationsCreate{}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg:               newApplication("", nil),
			wantExternalName: testApplicationKey,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			_, err := e.Create(context.Background(), tc.mg)

			if diff := cmp.Diff(tc.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Create() error -want +got:\n%s", diff)
			}

			if tc.wantExternalName != "" {
				if got := meta.GetExternalName(tc.mg); got != tc.wantExternalName {
					t.Errorf("Create() external name = %q, want %q", got, tc.wantExternalName)
				}
			}
		})
	}
}

// recordingClient returns a mock client that records every mutating call
// in order, failing the call whose record matches failOn.
func recordingClient(calls *[]string, failOn string) *fake.MockApplicationsClient {
	record := func(call string) (*http.Response, error) {
		*calls = append(*calls, call)
		if call == failOn {
			return nil, errBoom
		}

		return controllertest.Response(http.StatusOK), nil
	}

	return &fake.MockApplicationsClient{
		UpdateFn: func(opt *sonar.ApplicationsUpdateOptions) (*http.Response, error) {
			return record("update:" + opt.Name + ":" + opt.Description)
		},
		SetTagsFn: func(opt *sonar.ApplicationsSetTagsOptions) (*http.Response, error) {
			return record("setTags:" + strings.Join(opt.Tags, ","))
		},
		AddProjectFn: func(opt *sonar.ApplicationsAddProjectOptions) (*http.Response, error) {
			return record("add:" + opt.Project)
		},
		RemoveProjectFn: func(opt *sonar.ApplicationsRemoveProjectOptions) (*http.Response, error) {
			return record("remove:" + opt.Project)
		},
		CreateBranchFn: func(opt *sonar.ApplicationsCreateBranchOptions) (*http.Response, error) {
			return record("createBranch:" + opt.Branch + ":" + strings.Join(opt.Project, ",") + "=" + strings.Join(opt.ProjectBranch, ","))
		},
		UpdateBranchFn: func(opt *sonar.ApplicationsUpdateBranchOptions) (*http.Response, error) {
			return record("updateBranch:" + opt.Branch + ">" + opt.Name + ":" + strings.Join(opt.Project, ",") + "=" + strings.Join(opt.ProjectBranch, ","))
		},
		DeleteBranchFn: func(opt *sonar.ApplicationsDeleteBranchOptions) (*http.Response, error) {
			return record("deleteBranch:" + opt.Branch)
		},
	}
}

// TestUpdate tests the Update method.
func TestUpdate(t *testing.T) {
	t.Parallel()

	// driftedApplication returns an application whose observed state differs
	// from its spec in every managed aspect.
	driftedApplication := func() *v1alpha1.Application {
		app := newApplication(testApplicationKey, []string{"proj-a", "proj-c"},
			newBranch("release", "proj-a", "release-a"),
			newBranch("feature", "proj-c", "feature-c", "proj-a", "feature-a"),
		)
		app.Spec.ForProvider.Description = new("new description")
		app.Spec.ForProvider.Tags = &[]string{"team-a", "go"}
		app.Status.AtProvider = v1alpha1.ApplicationObservation{
			Name:        "Old Name",
			Description: "old description",
			Tags:        []string{"legacy"},
			Projects:    []string{"proj-a", "proj-b"},
			Branches: []v1alpha1.ApplicationBranchObservation{
				newBranchObservation("main", true, "proj-a", "main", "proj-b", "main"),
				newBranchObservation("release", false, "proj-a", "old-release"),
				newBranchObservation("stale", false, "proj-b", "stale-b"),
			},
		}

		return app
	}

	fullSync := []string{
		"update:" + testApplicationName + ":new description",
		"setTags:team-a,go",
		"add:proj-c",
		"deleteBranch:stale",
		"updateBranch:release>release:proj-a=release-a",
		"createBranch:feature:proj-a,proj-c=feature-a,feature-c",
		"remove:proj-b",
	}

	cases := map[string]struct {
		mg        *v1alpha1.Application
		failOn    string
		wantCalls []string
		err       error
	}{
		"ExternalNameNotSet": {
			mg:  newApplication("", nil),
			err: errors.Errorf(errExternalNameNotSet, "test-application"),
		},
		"FullSync": {
			mg:        driftedApplication(),
			wantCalls: fullSync,
		},
		"InSyncIsNoOp": {
			mg: func() *v1alpha1.Application {
				app := newApplication(testApplicationKey, []string{"proj-a"}, newBranch("release", "proj-a", "release-a"))
				app.Status.AtProvider = v1alpha1.ApplicationObservation{
					Name:        testApplicationName,
					Description: "unmanaged description",
					Tags:        []string{"unmanaged-tag"},
					Projects:    []string{"proj-a"},
					Branches: []v1alpha1.ApplicationBranchObservation{
						newBranchObservation("main", true, "proj-a", "main"),
						newBranchObservation("release", false, "proj-a", "release-a"),
					},
				}

				return app
			}(),
		},
		"UnmanagedDescriptionIsPreserved": {
			mg: func() *v1alpha1.Application {
				app := newApplication(testApplicationKey, nil)
				app.Status.AtProvider = v1alpha1.ApplicationObservation{Name: "Old Name", Description: "kept"}

				return app
			}(),
			wantCalls: []string{"update:" + testApplicationName + ":kept"},
		},
		"UpdateError": {
			mg:        driftedApplication(),
			failOn:    fullSync[0],
			wantCalls: fullSync[:1],
			err:       errors.Wrap(errBoom, errUpdateApplication),
		},
		"SetTagsError": {
			mg:        driftedApplication(),
			failOn:    fullSync[1],
			wantCalls: fullSync[:2],
			err:       errors.Wrap(errBoom, errSetTags),
		},
		"EmptyTagsAreCleared": {
			mg: func() *v1alpha1.Application {
				app := newApplication(testApplicationKey, nil)
				app.Spec.ForProvider.Tags = &[]string{}
				app.Status.AtProvider = v1alpha1.ApplicationObservation{Name: testApplicationName, Tags: []string{"legacy"}}

				return app
			}(),
			wantCalls: []string{"setTags:"},
		},
		"ReorderedTagsAreNoOp": {
			mg: func() *v1alpha1.Application {
				app := newApplication(testApplicationKey, nil)
				app.Spec.ForProvider.Tags = &[]string{"b", "a"}
				app.Status.AtProvider = v1alpha1.ApplicationObservation{Name: testApplicationName, Tags: []string{"a", "b"}}

				return app
			}(),
		},
		"AddProjectError": {
			mg:        driftedApplication(),
			failOn:    fullSync[2],
			wantCalls: fullSync[:3],
			err:       errors.Wrapf(errBoom, errAddProject, "proj-c"),
		},
		"DeleteBranchError": {
			mg:        driftedApplication(),
			failOn:    fullSync[3],
			wantCalls: fullSync[:4],
			err:       errors.Wrapf(errBoom, errDeleteBranch, "stale"),
		},
		"UpdateBranchError": {
			mg:        driftedApplication(),
			failOn:    fullSync[4],
			wantCalls: fullSync[:5],
			err:       errors.Wrapf(errBoom, errUpdateBranch, "release"),
		},
		"CreateBranchError": {
			mg:        driftedApplication(),
			failOn:    fullSync[5],
			wantCalls: fullSync[:6],
			err:       errors.Wrapf(errBoom, errCreateBranch, "feature"),
		},
		"RemoveProjectError": {
			mg:        driftedApplication(),
			failOn:    fullSync[6],
			wantCalls: fullSync,
			err:       errors.Wrapf(errBoom, errRemoveProject, "proj-b"),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var calls []string

			e := &external{client: recordingClient(&calls, tc.failOn)}
			_, err := e.Update(context.Background(), tc.mg)

			if diff := cmp.Diff(tc.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Update() error -want +got:\n%s", diff)
			}

			if diff := cmp.Diff(tc.wantCalls, calls); diff != "" {
				t.Errorf("Update() calls -want +got:\n%s", diff)
			}
		})
	}
}

// TestDelete tests the Delete method.
func TestDelete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		client *fake.MockApplicationsClient
		mg     *v1alpha1.Application
		err    error
	}{
		"EmptyExternalNameIsNoOp": {
			client: &fake.MockApplicationsClient{},
			mg:     newApplication("", nil),
		},
		"DeleteAPIError": {
			client: &fake.MockApplicationsClient{
				DeleteFn: func(_ *sonar.ApplicationsDeleteOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			mg:  newApplication(testApplicationKey, nil),
			err: errors.Wrap(errBoom, errDeleteApplication),
		},
		"AlreadyGone": {
			client: &fake.MockApplicationsClient{
				DeleteFn: func(_ *sonar.ApplicationsDeleteOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusNotFound), errBoom //nolint:nilnil // SonarQube returns the 404 response alongside the error
				},
			},
			mg: newApplication(testApplicationKey, nil),
		},
		"Success": {
			client: &fake.MockApplicationsClient{
				DeleteFn: func(opt *sonar.ApplicationsDeleteOptions) (*http.Response, error) {
					if opt.Application != testApplicationKey {
						return nil, errors.Errorf("unexpected application %q", opt.Application)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newApplication(testApplicationKey, nil),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			_, err := e.Delete(context.Background(), tc.mg)

			if diff := cmp.Diff(tc.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Delete() error -want +got:\n%s", diff)
			}
		})
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
