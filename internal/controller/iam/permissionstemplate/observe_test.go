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

package permissionstemplate

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/google/go-cmp/cmp"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

// permissionsTemplateTestID is a test permissions template ID.
const permissionsTemplateTestID = "template-id"

// singlePage is the paging of a response holding the whole dataset.
var singlePage = sonar.Paging{PageIndex: 1, PageSize: 100}

// TestObserve tests the Observe method.
func TestObserve(t *testing.T) {
	t.Parallel()

	baseTemplate := func() *v1alpha1.PermissionsTemplate {
		return withExternalName(&v1alpha1.PermissionsTemplate{
			ObjectMeta: metav1.ObjectMeta{Name: templateNameA},
			Spec: v1alpha1.PermissionsTemplateSpec{
				ForProvider: v1alpha1.PermissionsTemplateParameters{
					Name:               templateNameA,
					Description:        new("desc"),
					ProjectKeyPattern:  new("proj-.*"),
					Default:            new(false),
					CreatorPermissions: stringSlice("scan"),
					GroupPermissions: &[]v1alpha1.PermissionsTemplateGroupParameters{{
						Name:        "devs",
						Permissions: stringSlice("scan"),
					}},
					UserPermissions: &[]v1alpha1.PermissionsTemplateUserParameters{{
						Login:       "alice",
						Permissions: stringSlice("scan"),
					}},
				},
			},
		}, "template-id")
	}

	lateInitTemplate := func() *v1alpha1.PermissionsTemplate {
		return withExternalName(&v1alpha1.PermissionsTemplate{
			ObjectMeta: metav1.ObjectMeta{Name: "template-b"},
			Spec: v1alpha1.PermissionsTemplateSpec{
				ForProvider: v1alpha1.PermissionsTemplateParameters{Name: "template-b", Default: new(false)},
			},
		}, "template-id-b")
	}

	cases := map[string]struct {
		client  *fake.MockPermissionsTemplatesClient
		mg      *v1alpha1.PermissionsTemplate
		want    managed.ExternalObservation
		wantErr string
	}{
		"MissingExternalNameReturnsNotExists": {
			client: &fake.MockPermissionsTemplatesClient{},
			mg: &v1alpha1.PermissionsTemplate{
				ObjectMeta: metav1.ObjectMeta{Name: templateNameA},
			},
			want: managed.ExternalObservation{ResourceExists: false},
		},
		"SearchErrorReturnsWrappedError": {
			client: &fake.MockPermissionsTemplatesClient{
				SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
					return nil, controllertest.Response(http.StatusOK), errors.New("search failed")
				},
			},
			mg:      withExternalName(newPermissionsTemplate(templateNameA), templateNameA),
			want:    managed.ExternalObservation{},
			wantErr: "failed to observe PermissionsTemplate",
		},
		"NotFoundReturnsNotExists": {
			client: &fake.MockPermissionsTemplatesClient{
				SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
					return &sonar.PermissionsSearchTemplates{PermissionTemplates: []sonar.PermissionTemplate{}}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   withExternalName(newPermissionsTemplate(templateNameA), templateNameA),
			want: managed.ExternalObservation{ResourceExists: false},
		},
		"SuccessfulObserveWithoutLateInit": {
			client: &fake.MockPermissionsTemplatesClient{
				SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
					return &sonar.PermissionsSearchTemplates{
						PermissionTemplates: []sonar.PermissionTemplate{{
							ID:                "template-id",
							Name:              templateNameA,
							Description:       "desc",
							ProjectKeyPattern: "proj-.*",
							Permissions:       []sonar.PermissionsTemplatePermission{{Key: "scan", WithProjectCreator: true}},
						}},
					}, controllertest.Response(http.StatusOK), nil
				},
				TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
					return &sonar.PermissionsTemplateGroups{Groups: []sonar.PermissionsTemplateGroup{{Name: "devs", Permissions: []string{"scan"}}}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
				TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
					return &sonar.PermissionsTemplateUsers{Users: []sonar.PermissionsTemplateUser{{Login: "alice", Permissions: []string{"scan"}}}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   baseTemplate(),
			want: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: false},
		},
		"ObservedEmptyPermissionSubjectsAreIgnored": {
			client: &fake.MockPermissionsTemplatesClient{
				SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
					return &sonar.PermissionsSearchTemplates{
						PermissionTemplates: []sonar.PermissionTemplate{{
							ID:                "template-id-empty",
							Name:              "template-empty",
							Description:       "desc",
							ProjectKeyPattern: "proj-.*",
							Permissions:       []sonar.PermissionsTemplatePermission{{Key: "scan", WithProjectCreator: true}},
						}},
					}, controllertest.Response(http.StatusOK), nil
				},
				TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
					return &sonar.PermissionsTemplateGroups{Groups: []sonar.PermissionsTemplateGroup{{Name: "devs", Permissions: []string{}}, {Name: "devs", Permissions: []string{"scan"}}}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
				TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
					return &sonar.PermissionsTemplateUsers{Users: []sonar.PermissionsTemplateUser{{Login: "alice", Permissions: []string{}}, {Login: "alice", Permissions: []string{"scan"}}}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg: func() *v1alpha1.PermissionsTemplate {
				template := withExternalName(newPermissionsTemplate("template-empty"), "template-id-empty")
				template.Spec.ForProvider.Description = new("desc")
				template.Spec.ForProvider.ProjectKeyPattern = new("proj-.*")
				template.Spec.ForProvider.Default = new(false)
				template.Spec.ForProvider.CreatorPermissions = stringSlice("scan")
				template.Spec.ForProvider.GroupPermissions = &[]v1alpha1.PermissionsTemplateGroupParameters{{Name: "devs", Permissions: &[]string{"scan"}}}
				template.Spec.ForProvider.UserPermissions = &[]v1alpha1.PermissionsTemplateUserParameters{{Login: "alice", Permissions: &[]string{"scan"}}}

				return template
			}(),
			want: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: false},
		},
		"SuccessfulObserveWithLateInit": {
			client: &fake.MockPermissionsTemplatesClient{
				SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
					return &sonar.PermissionsSearchTemplates{
						PermissionTemplates: []sonar.PermissionTemplate{{
							ID:                "template-id-b",
							Name:              "template-b",
							Description:       "generated-desc",
							ProjectKeyPattern: "generated-pattern",
							Permissions:       []sonar.PermissionsTemplatePermission{{Key: "scan", WithProjectCreator: true}, {Key: "admin", WithProjectCreator: true}},
						}},
					}, controllertest.Response(http.StatusOK), nil
				},
				TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
					return &sonar.PermissionsTemplateGroups{Groups: []sonar.PermissionsTemplateGroup{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
				TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
					return &sonar.PermissionsTemplateUsers{Users: []sonar.PermissionsTemplateUser{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   lateInitTemplate(),
			want: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true},
		},
		"GroupsOrUsersErrorReturnsWrappedError": {
			client: &fake.MockPermissionsTemplatesClient{
				SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
					return &sonar.PermissionsSearchTemplates{
						PermissionTemplates: []sonar.PermissionTemplate{{ID: "template-id", Name: templateNameA}},
					}, controllertest.Response(http.StatusOK), nil
				},
				TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
					return nil, controllertest.Response(http.StatusOK), errors.New("groups failed")
				},
				TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
					return &sonar.PermissionsTemplateUsers{Users: []sonar.PermissionsTemplateUser{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg:      withExternalName(newPermissionsTemplate(templateNameA), "template-id"),
			want:    managed.ExternalObservation{},
			wantErr: "failed to observe PermissionsTemplate permissions",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Observe(context.Background(), tc.mg)

			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Observe() unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Observe() error = %v, want substring %q", err, tc.wantErr)
			}

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Fatalf("Observe() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestObserveLateInitializesDefault tests Observe late initializes default.
func TestObserveLateInitializesDefault(t *testing.T) {
	t.Parallel()

	template := withExternalName(&v1alpha1.PermissionsTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: "template-default"},
		Spec: v1alpha1.PermissionsTemplateSpec{
			ForProvider: v1alpha1.PermissionsTemplateParameters{Name: "template-default"},
		},
	}, "template-default-id")

	e := &external{client: &fake.MockPermissionsTemplatesClient{
		SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
			return &sonar.PermissionsSearchTemplates{
				PermissionTemplates: []sonar.PermissionTemplate{{
					ID:                "template-default-id",
					Name:              "template-default",
					Description:       "desc",
					ProjectKeyPattern: "proj-.*",
					Permissions:       []sonar.PermissionsTemplatePermission{{Key: "scan", WithProjectCreator: true}},
				}},
			}, controllertest.Response(http.StatusOK), nil
		},
		TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
			return &sonar.PermissionsTemplateGroups{Groups: []sonar.PermissionsTemplateGroup{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
		},
		TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
			return &sonar.PermissionsTemplateUsers{Users: []sonar.PermissionsTemplateUser{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
		},
	}}

	got, err := e.Observe(context.Background(), template)
	if err != nil {
		t.Fatalf("Observe() unexpected error: %v", err)
	}

	if !got.ResourceExists || !got.ResourceLateInitialized || !got.ResourceUpToDate {
		t.Fatalf("Observe() got %+v, want exists, late init, and up-to-date", got)
	}

	if template.Spec.ForProvider.Default == nil || *template.Spec.ForProvider.Default {
		t.Fatalf("Observe() default = %v, want false after late init", template.Spec.ForProvider.Default)
	}
}

// TestObserveReturnsExistsWhenExternalNameIsTemplateID tests Observe
// returns exists when external name is template ID.
func TestObserveReturnsExistsWhenExternalNameIsTemplateID(t *testing.T) {
	t.Parallel()

	template := withExternalName(newPermissionsTemplate(templateNameA), permissionsTemplateTestID)
	searchCalls := 0

	e := &external{client: &fake.MockPermissionsTemplatesClient{
		SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
			searchCalls++

			if opt.Query != "" {
				t.Fatalf("SearchFn query = %q, want empty query", opt.Query)
			}

			return &sonar.PermissionsSearchTemplates{PermissionTemplates: []sonar.PermissionTemplate{{ID: permissionsTemplateTestID, Name: templateNameA}}}, controllertest.Response(http.StatusOK), nil
		},
		TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
			return &sonar.PermissionsTemplateGroups{Groups: []sonar.PermissionsTemplateGroup{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
		},
		TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
			return &sonar.PermissionsTemplateUsers{Users: []sonar.PermissionsTemplateUser{}, Paging: singlePage}, controllertest.Response(http.StatusOK), nil
		},
	}}

	got, err := e.Observe(context.Background(), template)
	if err != nil {
		t.Fatalf("Observe() unexpected error: %v", err)
	}

	if !got.ResourceExists {
		t.Fatal("Observe() ResourceExists = false, want true")
	}

	if searchCalls == 0 {
		t.Fatal("SearchFn was not called")
	}
}

// TestObservePermissionsTemplate tests observing a PermissionsTemplate.
func TestObservePermissionsTemplate(t *testing.T) {
	t.Parallel()

	idLookupClient := &fake.MockPermissionsTemplatesClient{
		SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
			if opt.Query != "" {
				t.Fatalf("SearchFn query = %q, want empty query", opt.Query)
			}

			if opt.Page == 1 {
				return &sonar.PermissionsSearchTemplates{PermissionTemplates: []sonar.PermissionTemplate{{ID: permissionsTemplateTestID, Name: templateNameA}}, DefaultTemplates: []sonar.PermissionsDefaultTemplate{{TemplateID: permissionsTemplateTestID}}}, controllertest.Response(http.StatusOK), nil
			}

			return &sonar.PermissionsSearchTemplates{PermissionTemplates: []sonar.PermissionTemplate{}}, controllertest.Response(http.StatusOK), nil
		},
	}

	e := &external{client: idLookupClient}

	got, isDefault, err := e.observePermissionsTemplate(context.Background(), new(permissionsTemplateTestID), nil)
	if err != nil || got.ID != permissionsTemplateTestID || !isDefault {
		t.Fatalf("observePermissionsTemplate() got=%+v isDefault=%v err=%v", got, isDefault, err)
	}

	// Name lookups are served by the same unfiltered index as ID lookups.
	nameLookupClient := &fake.MockPermissionsTemplatesClient{
		SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
			if opt.Query != "" {
				t.Fatalf("SearchFn query = %q, want empty query", opt.Query)
			}

			return &sonar.PermissionsSearchTemplates{PermissionTemplates: []sonar.PermissionTemplate{{ID: permissionsTemplateTestID, Name: templateNameA}}, DefaultTemplates: []sonar.PermissionsDefaultTemplate{{TemplateID: permissionsTemplateTestID}}}, controllertest.Response(http.StatusOK), nil
		},
	}

	e = &external{client: nameLookupClient}

	got, isDefault, err = e.observePermissionsTemplate(context.Background(), nil, new(templateNameA))
	if err != nil || got.ID != permissionsTemplateTestID || !isDefault {
		t.Fatalf("observePermissionsTemplate() name-only got=%+v isDefault=%v err=%v", got, isDefault, err)
	}

	_, _, err = e.observePermissionsTemplate(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("observePermissionsTemplate(nil, nil) expected error")
	}

	errExternalClient := &external{client: &fake.MockPermissionsTemplatesClient{SearchFn: func(opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
		return nil, controllertest.Response(http.StatusOK), errors.New("search failed")
	}}}

	_, _, err = errExternalClient.observePermissionsTemplate(context.Background(), new(permissionsTemplateTestID), nil)
	if err == nil || !strings.Contains(err.Error(), "failed to search for PermissionsTemplate") {
		t.Fatalf("observePermissionsTemplate() error = %v", err)
	}
}

// TestObserveTemplatePermissionPagination tests permission pagination.
func TestObserveTemplatePermissionPagination(t *testing.T) {
	t.Parallel()

	groupsCalls := 0
	groupsClient := &fake.MockPermissionsTemplatesClient{
		TemplateGroupsFn: func(opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
			groupsCalls++

			if opt.Page == 1 {
				return &sonar.PermissionsTemplateGroups{
					Groups: make([]sonar.PermissionsTemplateGroup, 100),
					Paging: sonar.Paging{PageIndex: 1, PageSize: 100, Total: 101},
				}, controllertest.Response(http.StatusOK), nil
			}

			return &sonar.PermissionsTemplateGroups{
				Groups: []sonar.PermissionsTemplateGroup{{Name: "devs", Permissions: []string{"scan"}}},
				Paging: sonar.Paging{PageIndex: 2, PageSize: 100, Total: 101},
			}, controllertest.Response(http.StatusOK), nil
		},
	}

	groups, err := (&external{client: groupsClient}).observePermissionsTemplateGroups(context.Background(), permissionsTemplateTestID)
	if err != nil {
		t.Fatalf("observePermissionsTemplateGroups() unexpected error: %v", err)
	}

	if groupsCalls != 2 {
		t.Fatalf("observePermissionsTemplateGroups() calls = %d, want 2", groupsCalls)
	}

	if len(groups) != 101 {
		t.Fatalf("observePermissionsTemplateGroups() len = %d, want 101", len(groups))
	}

	usersCalls := 0
	usersClient := &fake.MockPermissionsTemplatesClient{
		TemplateUsersFn: func(opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
			usersCalls++

			if opt.Page == 1 {
				return &sonar.PermissionsTemplateUsers{
					Users:  make([]sonar.PermissionsTemplateUser, 100),
					Paging: sonar.Paging{PageIndex: 1, PageSize: 100, Total: 101},
				}, controllertest.Response(http.StatusOK), nil
			}

			return &sonar.PermissionsTemplateUsers{
				Users:  []sonar.PermissionsTemplateUser{{Login: "alice", Permissions: []string{"scan"}}},
				Paging: sonar.Paging{PageIndex: 2, PageSize: 100, Total: 101},
			}, controllertest.Response(http.StatusOK), nil
		},
	}

	users, err := (&external{client: usersClient}).observePermissionsTemplateUsers(context.Background(), permissionsTemplateTestID)
	if err != nil {
		t.Fatalf("observePermissionsTemplateUsers() unexpected error: %v", err)
	}

	if usersCalls != 2 {
		t.Fatalf("observePermissionsTemplateUsers() calls = %d, want 2", usersCalls)
	}

	if len(users) != 101 {
		t.Fatalf("observePermissionsTemplateUsers() len = %d, want 101", len(users))
	}
}
