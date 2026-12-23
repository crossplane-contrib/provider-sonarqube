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

package usergroupassociation

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// testName is the name of the Quality Gate or Quality Profile.
	testName = "Sonar way"
	// testLanguage is the language of the Quality Profile.
	testLanguage = "go"
	// testSubject is the group name or user login.
	testSubject = "alice"
	// testResourceName is the metadata.name of the resource.
	testResourceName = "test-association"
)

// errAPI is the error returned by a failing SonarQube.
var errAPI = errors.New("api error")

// principal is a group or user returned by a search.
type principal struct {
	name     string
	selected bool
}

// server is a fake SonarQube shared by the clients of every kind.
type server struct {
	// pages are the search results, one entry per page.
	pages [][]principal
	// status and err are the response to every request. A zero status is 200.
	status int
	err    error
	// writes are the options of the add and remove requests received.
	writes []any
}

// response returns the response to a request.
func (s *server) response() (*http.Response, error) {
	status := s.status
	if status == 0 {
		status = http.StatusOK
	}

	return &http.Response{StatusCode: status, Body: http.NoBody}, s.err //nolint:nilnil // SonarQube errors come with a response.
}

// write records the options of an add or remove request.
func (s *server) write(options any) (*http.Response, error) {
	s.writes = append(s.writes, options)

	return s.response()
}

// search returns the requested page of principals. It fails when the options
// do not only select the principals of the expected target.
func (s *server) search(page int64, expectedOptions bool) ([]principal, sonar.Paging, *http.Response, error) {
	const pageSize = 100

	paging := sonar.Paging{PageIndex: page, PageSize: pageSize, Total: int64(max(len(s.pages)-1, 0)*pageSize + 1)}

	if !expectedOptions {
		return nil, paging, nil, errors.New("unexpected search options")
	}

	resp, err := s.response()
	if err != nil || int(page) > len(s.pages) {
		return nil, paging, resp, err
	}

	return s.pages[page-1], paging, resp, nil
}

// fixture is a kind under test with the values expected for it.
type fixture[T resource.ModernManaged, C any] struct {
	kind kind[T, C]
	// newClient returns a client of the fake SonarQube.
	newClient func(s *server) C
	// newResource returns a resource without external name.
	newResource func(groupName, login *string) T
	// status returns the observation in the status of the resource.
	status func(association T) any
	// externalNameSuffix follows the subject in external names.
	externalNameSuffix string
	// wantStatus returns the status observed for a group or user.
	wantStatus func(groupName, login string) any
	// wantAdd and wantRemove return the options of the requests adding and
	// removing a group or user.
	wantAdd    func(subjectType, subject string) any
	wantRemove func(subjectType, subject string) any
}

// resource returns a resource without external name.
func (f fixture[T, C]) resource(subjectType, subject string) T {
	var association T
	if subjectType == iam.SubjectTypeGroup {
		association = f.newResource(&subject, nil)
	} else {
		association = f.newResource(nil, &subject)
	}

	association.SetName(testResourceName)

	return association
}

// existing returns a resource with the external name of its spec.
func (f fixture[T, C]) existing(subjectType, subject string) T {
	association := f.resource(subjectType, subject)
	meta.SetExternalName(association, f.kind.externalName(association))

	return association
}

// external returns an external client of the fake SonarQube.
func (f fixture[T, C]) external(s *server) *external[T, C] {
	return &external[T, C]{kind: f.kind, client: f.newClient(s)}
}

// observedStatus returns the status observed for a subject.
func (f fixture[T, C]) observedStatus(subjectType, subject string) any {
	if subjectType == iam.SubjectTypeGroup {
		return f.wantStatus(subject, "")
	}

	return f.wantStatus("", subject)
}

// checkError checks that err contains want, or is nil when want is empty.
func checkError(t *testing.T, err error, want string) {
	t.Helper()

	if (err != nil) != (want != "") || (err != nil && !strings.Contains(err.Error(), want)) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

// checkDiff reports the difference between want and got.
func checkDiff(t *testing.T, what string, want, got any) {
	t.Helper()

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s mismatch (-want +got):\n%s", what, diff)
	}
}

// run runs every test against the kind of the fixture, with a group and with
// a user.
func (f fixture[T, C]) run(t *testing.T) {
	t.Helper()

	t.Run(f.kind.gvk.Kind, func(t *testing.T) {
		t.Parallel()

		for _, subjectType := range []string{iam.SubjectTypeGroup, iam.SubjectTypeUser} {
			t.Run(subjectType, func(t *testing.T) {
				t.Parallel()

				t.Run("Observe", func(t *testing.T) { f.testObserve(t, subjectType) })
				t.Run("ObserveBeforeCreate", func(t *testing.T) { f.testObserveBeforeCreate(t, subjectType) })
				t.Run("CreateAndUpdate", func(t *testing.T) { f.testCreateAndUpdate(t, subjectType) })
				t.Run("Delete", func(t *testing.T) { f.testDelete(t, subjectType) })
			})
		}

		t.Run("NoSubject", f.testNoSubject)
		t.Run("InvalidExternalName", f.testInvalidExternalName)
		t.Run("Controller", f.testController)
	})
}

// testObserve tests observing an association with an external name.
func (f fixture[T, C]) testObserve(t *testing.T, subjectType string) {
	t.Helper()
	t.Parallel()

	const colonSubject = "team:dev"

	found := []principal{{name: testSubject, selected: true}}
	upToDate := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}

	cases := map[string]struct {
		server      server
		association T
		want        managed.ExternalObservation
		wantSubject string
		wantErr     string
	}{
		"Selected":         {server: server{pages: [][]principal{found}}, association: f.existing(subjectType, testSubject), want: upToDate, wantSubject: testSubject},
		"SelectedOnPage2":  {server: server{pages: [][]principal{{{name: "other", selected: true}}, found}}, association: f.existing(subjectType, testSubject), want: upToDate, wantSubject: testSubject},
		"SubjectWithColon": {server: server{pages: [][]principal{{{name: colonSubject, selected: true}}}}, association: f.existing(subjectType, colonSubject), want: upToDate, wantSubject: colonSubject},
		"Drifted": {
			server: server{pages: [][]principal{found}},
			association: func() T {
				association := f.resource(subjectType, "other")
				meta.SetExternalName(association, meta.GetExternalName(f.existing(subjectType, testSubject)))

				return association
			}(),
			want:        managed.ExternalObservation{ResourceExists: true},
			wantSubject: testSubject,
		},
		"Deselected":     {server: server{pages: [][]principal{{{name: testSubject}}}}, association: f.existing(subjectType, testSubject)},
		"NotFound":       {association: f.existing(subjectType, testSubject)},
		"TargetNotFound": {server: server{status: http.StatusNotFound, err: errAPI}, association: f.existing(subjectType, testSubject)},
		"SearchError":    {server: server{err: errAPI}, association: f.existing(subjectType, testSubject), wantErr: "cannot observe " + f.kind.gvk.Kind + ": cannot search quality "},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := f.external(&tc.server).Observe(context.Background(), tc.association)
			checkError(t, err, tc.wantErr)
			checkDiff(t, "Observe()", tc.want, got)

			wantStatus := f.wantStatus("", "")
			if tc.wantSubject != "" {
				wantStatus = f.observedStatus(subjectType, tc.wantSubject)
			}

			checkDiff(t, "status", wantStatus, f.status(tc.association))

			if available := tc.association.GetCondition(xpv1.TypeReady).Equal(xpv1.Available()); available != tc.want.ResourceExists {
				t.Errorf("available = %t, want %t", available, tc.want.ResourceExists)
			}
		})
	}
}

// testObserveBeforeCreate tests that an external name still at its
// metadata.name default is replaced by the real one, which the reconciler
// persists before Create runs. An interrupted Create then stays observable, so
// that its grant is revoked if the resource is deleted.
func (f fixture[T, C]) testObserveBeforeCreate(t *testing.T, subjectType string) {
	t.Helper()
	t.Parallel()

	association := f.resource(subjectType, testSubject)

	for current, want := range map[string]string{"": "", testResourceName: subjectType + ":" + testSubject + f.externalNameSuffix} {
		if current != "" {
			meta.SetExternalName(association, current)
		} else {
			meta.RemoveAnnotations(association, meta.AnnotationKeyExternalName)
		}

		got, err := f.external(&server{err: errAPI}).Observe(context.Background(), association)
		checkError(t, err, "")
		checkDiff(t, "Observe()", managed.ExternalObservation{}, got)
		checkDiff(t, "external name", want, meta.GetExternalName(association))
	}
}

// testCreateAndUpdate tests that both add the grant of the spec, and that only
// a successful Create sets the external name.
func (f fixture[T, C]) testCreateAndUpdate(t *testing.T, subjectType string) {
	t.Helper()
	t.Parallel()

	create := func(e *external[T, C], association T) error {
		got, err := e.Create(context.Background(), association)
		checkDiff(t, "Create()", managed.ExternalCreation{}, got)

		return err
	}
	update := func(e *external[T, C], association T) error {
		got, err := e.Update(context.Background(), association)
		checkDiff(t, "Update()", managed.ExternalUpdate{}, got)

		return err
	}

	cases := map[string]struct {
		call             func(e *external[T, C], association T) error
		err              error
		wantExternalName string
		wantErr          string
	}{
		"Create":      {call: create, wantExternalName: subjectType + ":" + testSubject + f.externalNameSuffix},
		"CreateError": {call: create, err: errAPI, wantErr: "cannot create " + f.kind.gvk.Kind + ": api error"},
		"Update":      {call: update},
		"UpdateError": {call: update, err: errAPI, wantErr: "cannot update " + f.kind.gvk.Kind + ": api error"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fakeServer := &server{err: tc.err}
			association := f.resource(subjectType, testSubject)

			checkError(t, tc.call(f.external(fakeServer), association), tc.wantErr)
			checkDiff(t, "requests", []any{f.wantAdd(subjectType, testSubject)}, fakeServer.writes)
			checkDiff(t, "external name", tc.wantExternalName, meta.GetExternalName(association))
		})
	}
}

// testDelete tests deleting existing and missing grants.
func (f fixture[T, C]) testDelete(t *testing.T, subjectType string) {
	t.Helper()
	t.Parallel()

	remove := []any{f.wantRemove(subjectType, testSubject)}

	cases := map[string]struct {
		server      server
		association T
		wantWrites  []any
		wantErr     string
	}{
		"Success":        {association: f.existing(subjectType, testSubject), wantWrites: remove},
		"NotFound":       {server: server{status: http.StatusNotFound, err: errAPI}, association: f.existing(subjectType, testSubject), wantWrites: remove},
		"Error":          {server: server{err: errAPI}, association: f.existing(subjectType, testSubject), wantWrites: remove, wantErr: "cannot delete " + f.kind.gvk.Kind + ": api error"},
		"NoExternalName": {association: f.resource(subjectType, testSubject)},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := f.external(&tc.server)

			_, err := e.Delete(context.Background(), tc.association)
			checkError(t, err, tc.wantErr)
			checkDiff(t, "requests", tc.wantWrites, tc.server.writes)

			if !tc.association.GetCondition(xpv1.TypeReady).Equal(xpv1.Deleting()) {
				t.Error("Delete() did not set the Deleting condition")
			}

			checkError(t, e.Disconnect(context.Background()), "")
		})
	}
}

// testNoSubject tests that a spec with neither a group nor a user is rejected.
func (f fixture[T, C]) testNoSubject(t *testing.T) {
	t.Parallel()

	fakeServer := &server{}

	_, err := f.external(fakeServer).Create(context.Background(), f.newResource(nil, nil))
	checkError(t, err, "exactly one of groupName or login must be set")
	checkDiff(t, "requests", []any(nil), fakeServer.writes)
}

// testInvalidExternalName tests that deleting a resource with an unparseable
// external name fails without any request.
func (f fixture[T, C]) testInvalidExternalName(t *testing.T) {
	t.Parallel()

	fakeServer := &server{}
	association := f.resource(iam.SubjectTypeGroup, testSubject)
	meta.SetExternalName(association, testResourceName)

	_, err := f.external(fakeServer).Delete(context.Background(), association)
	checkError(t, err, "cannot delete "+f.kind.gvk.Kind+": invalid external name format")
	checkDiff(t, "requests", []any(nil), fakeServer.writes)
}

// gate records the registered GVKs.
type gate map[schema.GroupVersionKind]bool

// Register records the GVKs.
func (g gate) Register(_ func(), gvks ...schema.GroupVersionKind) {
	for _, gvk := range gvks {
		g[gvk] = true
	}
}

// Set does nothing.
func (gate) Set(schema.GroupVersionKind, bool) bool {
	return false
}

// testController tests that the kind is registered with the gate, and that its
// controller creates complete external clients.
func (f fixture[T, C]) testController(t *testing.T) {
	t.Parallel()

	registered := gate{}
	options := helpers.Options{Options: controller.DefaultOptions()}
	options.Gate = registered

	checkError(t, SetupGated(nil, options), "")

	if !registered[f.kind.gvk] || len(registered) != 2 {
		t.Errorf("SetupGated() registered %v, want 2 kinds including %v", registered, f.kind.gvk)
	}

	got, ok := f.kind.controller().NewExternal(nil, common.Config{BaseURL: "http://localhost:9000", AuthType: common.PersonalAccessToken, Token: "token"}).(*external[T, C])
	if !ok || any(got.client) == nil || got.kind.gvk != f.kind.gvk {
		t.Errorf("NewExternal() = %#v, want a complete external client", got)
	}
}
