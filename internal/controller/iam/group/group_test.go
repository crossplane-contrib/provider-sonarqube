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

package group

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

const (
	// provisioningPerm is the provisioning permission for testing.
	provisioningPerm = "provisioning"
	// adminPerm is the admin permission for testing.
	adminPerm = "admin"
	// scanPerm is the scan permission for testing.
	scanPerm = "scan"
)

// Unlike many Kubernetes projects Crossplane does not use third party testing
// libraries, per the common Go test review comments. Crossplane encourages the
// use of table driven unit tests. The tests of the crossplane-runtime project
// are representative of the testing style Crossplane encourages.
//
// https://github.com/golang/go/wiki/TestComments
// https://github.com/crossplane/crossplane/blob/master/CONTRIBUTING.md#contributing-code

// newTestGroup creates a test Group resource.
func newTestGroup(externalName string, spec v1alpha1.GroupParameters) *v1alpha1.Group {
	g := &v1alpha1.Group{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test-group",
			Annotations: map[string]string{},
		},
		Spec: v1alpha1.GroupSpec{ForProvider: spec},
	}

	if externalName != "" {
		meta.SetExternalName(g, externalName)
	}

	return g
}

// TestObserve tests observing Group resource state.
func TestObserve(t *testing.T) {
	t.Parallel()

	tDesc := "engineering"

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Group
	}

	type want struct {
		observation managed.ExternalObservation
		errSubstr   string
	}

	cases := map[string]struct {
		client *fake.MockGroupsClient
		args   args
		want   want
	}{
		"EmptyExternalNameReturnsNotExists": {
			client: &fake.MockGroupsClient{},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("", v1alpha1.GroupParameters{Name: "devs"}),
			},
			want: want{observation: managed.ExternalObservation{ResourceExists: false}},
		},
		"FetchNotFoundReturnsNotExists": {
			client: &fake.MockGroupsClient{
				GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return nil, controllertest.Response(http.StatusNotFound), errors.New("not found")
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"}),
			},
			want: want{observation: managed.ExternalObservation{ResourceExists: false}},
		},
		"FetchErrorReturnsWrappedError": {
			client: &fake.MockGroupsClient{
				GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return nil, controllertest.Response(http.StatusInternalServerError), errors.New("api error")
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"}),
			},
			want: want{errSubstr: errObserveGroup},
		},
		"SuccessfulObserveUpToDate": {
			client: &fake.MockGroupsClient{
				GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs", Description: "engineering"}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg: newTestGroup("group-1", v1alpha1.GroupParameters{
					Name:        "devs",
					Description: &tDesc,
				}),
			},
			want: want{observation: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: false, ConnectionDetails: managed.ConnectionDetails{}}},
		},
		"SuccessfulObserveLateInitialization": {
			client: &fake.MockGroupsClient{
				GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs", Description: "engineering"}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Description: nil}),
			},
			want: want{observation: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true, ConnectionDetails: managed.ConnectionDetails{}}},
		},
		"SuccessfulObserveNotUpToDate": {
			client: &fake.MockGroupsClient{
				GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "group-1", Name: "admins", Description: "engineering"}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Description: &tDesc}),
			},
			want: want{observation: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false, ResourceLateInitialized: false, ConnectionDetails: managed.ConnectionDetails{}}},
		},
		"SuccessfulObserveEmptyFieldsDoNotLateInitialize": {
			client: &fake.MockGroupsClient{
				GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs", Description: ""}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Description: nil}),
			},
			want: want{observation: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: false, ConnectionDetails: managed.ConnectionDetails{}}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{groupClient: tc.client, permissionsClient: &fake.MockPermissionsClient{}}
			got, err := e.Observe(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Observe", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.observation, got); diff != "" {
				t.Errorf("Observe() mismatch (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("ObserveWritesStatusObservation", func(t *testing.T) {
		t.Parallel()

		group := newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"})
		e := &external{groupClient: &fake.MockGroupsClient{
			GetGroupFn: func(_ string) (*sonar.AuthorizationsGroup, *http.Response, error) {
				return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs", Description: "engineering", Managed: true, Default: false}, controllertest.Response(http.StatusOK), nil
			},
		}, permissionsClient: &fake.MockPermissionsClient{}}

		_, err := e.Observe(context.Background(), group)
		if err != nil {
			t.Fatalf("Observe() unexpected error: %v", err)
		}

		if group.Status.AtProvider.ID != "group-1" || group.Status.AtProvider.Name != "devs" {
			t.Fatalf("Observe() status not updated correctly: %+v", group.Status.AtProvider)
		}
	})
}

// TestCreate tests creating a Group resource.
func TestCreate(t *testing.T) {
	t.Parallel()

	description := "engineering"

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Group
	}

	type want struct {
		creation  managed.ExternalCreation
		errSubstr string
	}

	cases := map[string]struct {
		client *fake.MockGroupsClient
		args   args
		want   want
	}{
		"CreateFails": {
			client: &fake.MockGroupsClient{
				CreateGroupFn: func(_ *sonar.AuthorizationsCreateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return nil, nil, errors.New("create error")
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("", v1alpha1.GroupParameters{Name: "devs", Description: &description}),
			},
			want: want{errSubstr: errCreateGroup},
		},
		"CreateReturnsNilGroup": {
			client: &fake.MockGroupsClient{
				CreateGroupFn: func(_ *sonar.AuthorizationsCreateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return nil, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("", v1alpha1.GroupParameters{Name: "devs"}),
			},
			want: want{errSubstr: errNoGroupID},
		},
		"CreateReturnsEmptyID": {
			client: &fake.MockGroupsClient{
				CreateGroupFn: func(_ *sonar.AuthorizationsCreateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "", Name: "devs"}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("", v1alpha1.GroupParameters{Name: "devs"}),
			},
			want: want{errSubstr: errNoGroupID},
		},
		"SuccessfulCreate": {
			client: &fake.MockGroupsClient{
				CreateGroupFn: func(_ *sonar.AuthorizationsCreateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs"}, controllertest.Response(http.StatusCreated), nil
				},
			},
			args: args{
				ctx: context.Background(),
				mg:  newTestGroup("", v1alpha1.GroupParameters{Name: "devs", Description: &description}),
			},
			want: want{creation: managed.ExternalCreation{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{groupClient: tc.client, permissionsClient: &fake.MockPermissionsClient{}}
			got, err := e.Create(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Create", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.creation, got); diff != "" {
				t.Errorf("Create() mismatch (-want +got):\n%s", diff)
			}

			if name == "SuccessfulCreate" {
				if gotName := meta.GetExternalName(tc.args.mg); gotName != "group-1" {
					t.Fatalf("Create() external name = %q, want %q", gotName, "group-1")
				}
			}
		})
	}

	t.Run("CreatePassesExpectedOptions", func(t *testing.T) {
		t.Parallel()

		desc := "engineering"
		group := newTestGroup("", v1alpha1.GroupParameters{Name: "devs", Description: &desc})

		called := false
		e := &external{groupClient: &fake.MockGroupsClient{
			CreateGroupFn: func(opt *sonar.AuthorizationsCreateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
				called = true

				if opt == nil || opt.Name != "devs" || opt.Description != desc {
					t.Fatalf("Create() unexpected options: %+v", opt)
				}

				return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs"}, controllertest.Response(http.StatusCreated), nil
			},
		}, permissionsClient: &fake.MockPermissionsClient{}}

		_, err := e.Create(context.Background(), group)
		if err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}

		if !called {
			t.Fatal("Create() expected CreateGroup to be called")
		}
	})
}

// TestUpdate tests updating a Group resource.
//
//nolint:gocognit // Table-driven test plus focused subtests for permission update branches.
func TestUpdate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Group
	}

	type want struct {
		update    managed.ExternalUpdate
		errSubstr string
	}

	cases := map[string]struct {
		client *fake.MockGroupsClient
		args   args
		want   want
	}{
		"EmptyExternalName": {
			client: &fake.MockGroupsClient{},
			args:   args{ctx: context.Background(), mg: newTestGroup("", v1alpha1.GroupParameters{Name: "devs"})},
			want:   want{errSubstr: "cannot update Group without external name"},
		},
		"UpdateFails": {
			client: &fake.MockGroupsClient{
				UpdateGroupFn: func(_ string, _ *sonar.AuthorizationsUpdateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return nil, nil, errors.New("update error")
				},
			},
			args: args{ctx: context.Background(), mg: newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"})},
			want: want{errSubstr: errUpdateGroup},
		},
		"SuccessfulUpdate": {
			client: &fake.MockGroupsClient{
				UpdateGroupFn: func(_ string, _ *sonar.AuthorizationsUpdateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
					return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs"}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"})},
			want: want{update: managed.ExternalUpdate{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{groupClient: tc.client, permissionsClient: &fake.MockPermissionsClient{}}
			got, err := e.Update(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Update", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.update, got); diff != "" {
				t.Errorf("Update() mismatch (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("UpdatePassesExternalNameAndOptions", func(t *testing.T) {
		t.Parallel()

		desc := "engineering"
		group := newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Description: &desc})

		e := &external{groupClient: &fake.MockGroupsClient{
			UpdateGroupFn: func(groupID string, opt *sonar.AuthorizationsUpdateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
				if groupID != "group-1" {
					t.Fatalf("Update() groupID = %q, want %q", groupID, "group-1")
				}

				if opt == nil || opt.Name != "devs" || opt.Description == nil || *opt.Description != desc {
					t.Fatalf("Update() unexpected options: %+v", opt)
				}

				return &sonar.AuthorizationsGroup{Id: "group-1"}, controllertest.Response(http.StatusOK), nil
			},
		}, permissionsClient: &fake.MockPermissionsClient{}}

		_, err := e.Update(context.Background(), group)
		if err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}
	})

	t.Run("UpdateAppliesPermissionDelta", func(t *testing.T) {
		t.Parallel()

		specPermissions := []string{adminPerm, provisioningPerm}
		group := newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Permissions: &specPermissions})
		group.Status.AtProvider.Permissions = []string{adminPerm, scanPerm}

		added := false
		removed := false

		e := &external{
			groupClient: &fake.MockGroupsClient{UpdateGroupFn: func(_ string, _ *sonar.AuthorizationsUpdateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
				return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs"}, controllertest.Response(http.StatusOK), nil
			}},
			permissionsClient: &fake.MockPermissionsClient{
				AddGroupFn: func(opt *sonar.PermissionsAddGroupOptions) (*http.Response, error) {
					if opt == nil || opt.GroupName != "devs" || opt.Permission != provisioningPerm {
						t.Fatalf("AddGroup() unexpected options: %+v", opt)
					}

					added = true

					return controllertest.Response(http.StatusOK), nil
				},
				RemoveGroupFn: func(opt *sonar.PermissionsRemoveGroupOptions) (*http.Response, error) {
					if opt == nil || opt.GroupName != "devs" || opt.Permission != "scan" {
						t.Fatalf("RemoveGroup() unexpected options: %+v", opt)
					}

					removed = true

					return controllertest.Response(http.StatusOK), nil
				},
			},
		}

		_, err := e.Update(context.Background(), group)
		if err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}

		if !added {
			t.Fatal("Update() expected AddGroup to be called")
		}

		if !removed {
			t.Fatal("Update() expected RemoveGroup to be called")
		}
	})

	t.Run("UpdateReturnsAddPermissionError", func(t *testing.T) {
		t.Parallel()

		specPermissions := []string{adminPerm, provisioningPerm}
		group := newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Permissions: &specPermissions})
		group.Status.AtProvider.Permissions = []string{"admin"}

		e := &external{
			groupClient: &fake.MockGroupsClient{UpdateGroupFn: func(_ string, _ *sonar.AuthorizationsUpdateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
				return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs"}, controllertest.Response(http.StatusOK), nil
			}},
			permissionsClient: &fake.MockPermissionsClient{
				AddGroupFn: func(_ *sonar.PermissionsAddGroupOptions) (*http.Response, error) {
					//nolint:nilnil // Intentional: simulating partial HTTP failure.
					return controllertest.Response(http.StatusInternalServerError), errors.New("cannot add")
				},
			},
		}

		_, err := e.Update(context.Background(), group)
		if err == nil {
			t.Fatal("Update() expected error, got nil")
		}

		if !strings.Contains(err.Error(), "cannot add permission provisioning to group") {
			t.Fatalf("Update() error = %q, want contains add permission context", err.Error())
		}
	})

	t.Run("UpdateReturnsRemovePermissionError", func(t *testing.T) {
		t.Parallel()

		specPermissions := []string{"admin"}
		group := newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs", Permissions: &specPermissions})
		group.Status.AtProvider.Permissions = []string{adminPerm, scanPerm}

		e := &external{
			groupClient: &fake.MockGroupsClient{UpdateGroupFn: func(_ string, _ *sonar.AuthorizationsUpdateGroupOptions) (*sonar.AuthorizationsGroup, *http.Response, error) {
				return &sonar.AuthorizationsGroup{Id: "group-1", Name: "devs"}, controllertest.Response(http.StatusOK), nil
			}},
			permissionsClient: &fake.MockPermissionsClient{
				RemoveGroupFn: func(_ *sonar.PermissionsRemoveGroupOptions) (*http.Response, error) {
					//nolint:nilnil // Intentional: simulating partial HTTP failure.
					return controllertest.Response(http.StatusInternalServerError), errors.New("cannot remove")
				},
			},
		}

		_, err := e.Update(context.Background(), group)
		if err == nil {
			t.Fatal("Update() expected error, got nil")
		}

		if !strings.Contains(err.Error(), "cannot remove permission scan from group") {
			t.Fatalf("Update() error = %q, want contains remove permission context", err.Error())
		}
	})
}

// TestDelete tests deleting a Group resource.
func TestDelete(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Group
	}

	type want struct {
		deletion  managed.ExternalDelete
		errSubstr string
	}

	cases := map[string]struct {
		client *fake.MockGroupsClient
		args   args
		want   want
	}{
		"NoExternalNameReturnsSuccess": {
			client: &fake.MockGroupsClient{},
			args:   args{ctx: context.Background(), mg: newTestGroup("", v1alpha1.GroupParameters{Name: "devs"})},
			want:   want{deletion: managed.ExternalDelete{}},
		},
		"DeleteFails": {
			client: &fake.MockGroupsClient{
				DeleteGroupFn: func(_ string) (*http.Response, error) {
					//nolint:nilnil // Intentional: simulating partial HTTP failure.
					return controllertest.Response(http.StatusInternalServerError), errors.New("delete error")
				},
			},
			args: args{ctx: context.Background(), mg: newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"})},
			want: want{errSubstr: errDeleteGroup},
		},
		"AlreadyDeletedGroupReturnsSuccess": {
			client: &fake.MockGroupsClient{
				DeleteGroupFn: func(_ string) (*http.Response, error) {
					//nolint:nilnil // Intentional: simulating partial HTTP failure.
					return controllertest.Response(http.StatusNotFound), errors.New("not found")
				},
			},
			args: args{ctx: context.Background(), mg: newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"})},
			want: want{deletion: managed.ExternalDelete{}},
		},
		"SuccessfulDelete": {
			client: &fake.MockGroupsClient{
				DeleteGroupFn: func(_ string) (*http.Response, error) {
					return controllertest.Response(http.StatusNoContent), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"})},
			want: want{deletion: managed.ExternalDelete{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{groupClient: tc.client, permissionsClient: &fake.MockPermissionsClient{}}
			got, err := e.Delete(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Delete", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.deletion, got); diff != "" {
				t.Errorf("Delete() mismatch (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("DeleteUsesExternalName", func(t *testing.T) {
		t.Parallel()

		called := false
		e := &external{groupClient: &fake.MockGroupsClient{
			DeleteGroupFn: func(groupID string) (*http.Response, error) {
				called = true

				if groupID != "group-1" {
					t.Fatalf("Delete() groupID = %q, want %q", groupID, "group-1")
				}

				return controllertest.Response(http.StatusNoContent), nil
			},
		}, permissionsClient: &fake.MockPermissionsClient{}}

		_, err := e.Delete(context.Background(), newTestGroup("group-1", v1alpha1.GroupParameters{Name: "devs"}))
		if err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}

		if !called {
			t.Fatal("Delete() expected DeleteGroup to be called")
		}
	})
}

// TestComputePermissionsDelta tests computing the difference
// between desired and observed permissions.
func TestComputePermissionsDelta(t *testing.T) {
	t.Parallel()

	sorted := func(in []string) []string {
		if in == nil {
			return nil
		}

		out := append([]string(nil), in...)
		sort.Strings(out)

		return out
	}

	cases := map[string]struct {
		specPermissions     *[]string
		observedPermissions []string
		wantAdd             []string
		wantRemove          []string
	}{
		"NilSpecReturnsNoChanges": {
			specPermissions:     nil,
			observedPermissions: []string{adminPerm},
			wantAdd:             nil,
			wantRemove:          nil,
		},
		"IdenticalReturnsNoChanges": {
			specPermissions:     new([]string{"admin", "scan"}),
			observedPermissions: []string{"scan", "admin"},
			wantAdd:             nil,
			wantRemove:          nil,
		},
		"AddsMissingPermissions": {
			specPermissions:     new([]string{adminPerm, scanPerm, provisioningPerm}),
			observedPermissions: []string{"admin", "scan"},
			wantAdd:             []string{"provisioning"},
			wantRemove:          nil,
		},
		"RemovesExtraPermissions": {
			specPermissions:     new([]string{adminPerm}),
			observedPermissions: []string{"admin", "scan"},
			wantAdd:             nil,
			wantRemove:          []string{"scan"},
		},
		"AddsAndRemoves": {
			specPermissions:     new([]string{adminPerm, provisioningPerm}),
			observedPermissions: []string{"admin", "scan"},
			wantAdd:             []string{"provisioning"},
			wantRemove:          []string{"scan"},
		},
		"EmptySpecRemovesAllObserved": {
			specPermissions:     new([]string{}),
			observedPermissions: []string{"admin", "scan"},
			wantAdd:             nil,
			wantRemove:          []string{"admin", "scan"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gotAdd, gotRemove := computePermissionsDelta(tc.specPermissions, tc.observedPermissions)

			if diff := cmp.Diff(sorted(tc.wantAdd), sorted(gotAdd)); diff != "" {
				t.Fatalf("computePermissionsDelta() add mismatch (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(sorted(tc.wantRemove), sorted(gotRemove)); diff != "" {
				t.Fatalf("computePermissionsDelta() remove mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestAddGroupPermissions tests adding permissions to a Group.
func TestAddGroupPermissions(t *testing.T) { //nolint:gocognit,wsl // Table-driven test with deeply nested anonymous functions.
	t.Parallel()

	cases := map[string]struct {
		permissions         []string
		clientFn            func() iam.PermissionsClient
		wantErrSubstr       string
		wantCallCount       int
		wantCallPermissions []string
	}{
		"EmptyPermissions": {
			permissions: []string{},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{}
			},
			wantCallCount: 0,
		},
		"SinglePermission": {
			permissions: []string{"provisioning"},
			clientFn: func() iam.PermissionsClient {
				callCount := 0

				return &fake.MockPermissionsClient{
					AddGroupFn: func(opt *sonar.PermissionsAddGroupOptions) (*http.Response, error) {
						callCount++

						if opt.Permission != provisioningPerm {
							t.Fatalf("AddGroup() permission = %q, want %q", opt.Permission, "provisioning")
						}

						return controllertest.Response(http.StatusOK), nil
					},
				}
			},
			wantCallCount: 1,
		},
		"MultiplePermissions": {
			permissions: []string{"provisioning", "admin", "scan"},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{
					AddGroupFn: func(opt *sonar.PermissionsAddGroupOptions) (*http.Response, error) {
						if opt == nil {
							t.Fatal("AddGroup() expected non-nil options")
						}

						return controllertest.Response(http.StatusOK), nil
					},
				}
			},
			wantCallCount: 3,
		},
		"PermissionAddError": {
			permissions: []string{"provisioning"},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{
					AddGroupFn: func(opt *sonar.PermissionsAddGroupOptions) (*http.Response, error) {
						return controllertest.Response(http.StatusInternalServerError), errors.New("server error")
					},
				}
			},
			wantErrSubstr: "cannot add permission provisioning to group",
		},
		"MultipleWithOneError": {
			permissions: []string{"provisioning", "admin"},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{
					AddGroupFn: func(opt *sonar.PermissionsAddGroupOptions) (*http.Response, error) {
						if opt.Permission == adminPerm {
							return controllertest.Response(http.StatusInternalServerError), errors.New("admin error")
						}

						return controllertest.Response(http.StatusOK), nil
					},
				}
			},
			wantErrSubstr: "cannot add permission admin to group",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := tc.clientFn()
			errChan := make(chan error, len(tc.permissions))
			e := &external{groupClient: &fake.MockGroupsClient{}, permissionsClient: client}

			e.addGroupPermissions(context.Background(), "devs", tc.permissions, errChan)
			close(errChan)

			var errs []error

			for err := range errChan {
				if err != nil {
					errs = append(errs, err)
				}
			}

			if tc.wantErrSubstr != "" {
				if len(errs) == 0 {
					t.Fatalf("addGroupPermissions() expected error containing %q, got nil", tc.wantErrSubstr)
				}

				found := false

				for _, err := range errs {
					if strings.Contains(err.Error(), tc.wantErrSubstr) {
						found = true

						break
					}
				}

				if !found {
					t.Fatalf("addGroupPermissions() errors = %v, want one containing %q", errs, tc.wantErrSubstr)
				}

				return
			}

			if len(errs) > 0 {
				t.Fatalf("addGroupPermissions() unexpected errors: %v", errs)
			}
		})
	}
}

// TestRemoveGroupPermissions tests removing permissions from a Group.
func TestRemoveGroupPermissions(t *testing.T) { //nolint:gocognit,wsl // Table-driven test with deeply nested anonymous functions.
	t.Parallel()

	cases := map[string]struct {
		permissions   []string
		clientFn      func() iam.PermissionsClient
		wantErrSubstr string
		wantCallCount int
	}{
		"EmptyPermissions": {
			permissions: []string{},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{}
			},
			wantCallCount: 0,
		},
		"SinglePermission": {
			permissions: []string{"provisioning"},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{
					RemoveGroupFn: func(opt *sonar.PermissionsRemoveGroupOptions) (*http.Response, error) {
						if opt.Permission != provisioningPerm {
							t.Fatalf("RemoveGroup() permission = %q, want %q", opt.Permission, "provisioning")
						}

						return controllertest.Response(http.StatusOK), nil
					},
				}
			},
			wantCallCount: 1,
		},
		"MultiplePermissions": {
			permissions: []string{"provisioning", "admin", "scan"},
			clientFn: func() iam.PermissionsClient {
				// RemoveGroup is called concurrently, one goroutine per
				// permission.
				var callCount atomic.Int32

				return &fake.MockPermissionsClient{
					RemoveGroupFn: func(opt *sonar.PermissionsRemoveGroupOptions) (*http.Response, error) {
						if count := callCount.Add(1); count > 3 {
							t.Errorf("RemoveGroup() called too many times: %d", count)
						}

						return controllertest.Response(http.StatusOK), nil
					},
				}
			},
			wantCallCount: 3,
		},
		"PermissionRemoveError": {
			permissions: []string{"provisioning"},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{
					RemoveGroupFn: func(opt *sonar.PermissionsRemoveGroupOptions) (*http.Response, error) {
						return controllertest.Response(http.StatusInternalServerError), errors.New("server error")
					},
				}
			},
			wantErrSubstr: "cannot remove permission provisioning from group",
		},
		"MultipleWithOneError": {
			permissions: []string{"provisioning", "admin"},
			clientFn: func() iam.PermissionsClient {
				return &fake.MockPermissionsClient{
					RemoveGroupFn: func(opt *sonar.PermissionsRemoveGroupOptions) (*http.Response, error) {
						if opt.Permission == adminPerm {
							return controllertest.Response(http.StatusInternalServerError), errors.New("admin revoke error")
						}

						return controllertest.Response(http.StatusOK), nil
					},
				}
			},
			wantErrSubstr: "cannot remove permission admin from group",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := tc.clientFn()
			errChan := make(chan error, len(tc.permissions))
			e := &external{groupClient: &fake.MockGroupsClient{}, permissionsClient: client}

			e.removeGroupPermissions(context.Background(), "devs", tc.permissions, errChan)
			close(errChan)

			var errs []error

			for err := range errChan {
				if err != nil {
					errs = append(errs, err)
				}
			}

			if tc.wantErrSubstr != "" {
				if len(errs) == 0 {
					t.Fatalf("removeGroupPermissions() expected error containing %q, got nil", tc.wantErrSubstr)
				}

				found := false

				for _, err := range errs {
					if strings.Contains(err.Error(), tc.wantErrSubstr) {
						found = true

						break
					}
				}

				if !found {
					t.Fatalf("removeGroupPermissions() errors = %v, want one containing %q", errs, tc.wantErrSubstr)
				}

				return
			}

			if len(errs) > 0 {
				t.Fatalf("removeGroupPermissions() unexpected errors: %v", errs)
			}
		})
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
