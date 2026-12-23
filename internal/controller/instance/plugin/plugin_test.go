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

package plugin

import (
	"context"
	"net/http"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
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
	// testPluginKey is the plugin key used across tests.
	testPluginKey = "findbugs"
)

// newPluginDeleting builds a Plugin with DeletionTimestamp set,
// simulating a CR that has been marked for deletion.
func newPluginDeleting(key, externalName string) *v1alpha1.Plugin {
	p := newPlugin(key, externalName)
	now := metav1.Now()
	p.DeletionTimestamp = &now

	return p
}

// newPlugin builds a Plugin resource with the given key and optional
// external name.
func newPlugin(key, externalName string) *v1alpha1.Plugin {
	p := &v1alpha1.Plugin{
		ObjectMeta: metav1.ObjectMeta{Name: "test-plugin"},
		Spec: v1alpha1.PluginSpec{
			ForProvider: v1alpha1.PluginParameters{Key: key},
		},
	}
	if externalName != "" {
		meta.SetExternalName(p, externalName)
	}

	return p
}

// errBoom is a generic test error.
var errBoom = errors.New("boom")

// observeArgs holds the inputs for an Observe table-driven test case.
type observeArgs struct {
	ctx context.Context
	mg  *v1alpha1.Plugin
}

// observeWant holds the expected outputs for an Observe test case.
type observeWant struct {
	o   managed.ExternalObservation
	err error
}

// runObserveCases runs a table of Observe test cases in parallel.
func runObserveCases(t *testing.T, cases map[string]struct {
	client *fake.MockPluginsClient
	args   observeArgs
	want   observeWant
}) {
	t.Helper()

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Observe(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Observe() error -want +got:\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Observe() observation -want +got:\n%s", diff)
			}
		})
	}
}

// TestCreate tests the Create method.
func TestCreate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Plugin
	}

	type want struct {
		o            managed.ExternalCreation
		err          error
		externalName string
	}

	cases := map[string]struct {
		client *fake.MockPluginsClient
		args   args
		want   want
	}{
		"InstallAPIError": {
			client: &fake.MockPluginsClient{
				InstallFn: func(_ *sonar.PluginsInstallOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, "")},
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errBoom, errInstallPlugin),
			},
		},
		"SuccessSetsExternalNameToKey": {
			client: &fake.MockPluginsClient{
				InstallFn: func(_ *sonar.PluginsInstallOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, "")},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPluginKey,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Create(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Create() error -want +got:\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Create() result -want +got:\n%s", diff)
			}

			if tc.want.externalName != "" {
				p := tc.args.mg
				if got := meta.GetExternalName(p); got != tc.want.externalName {
					t.Errorf("Create() external name = %q, want %q", got, tc.want.externalName)
				}
			}
		})
	}
}

// TestCreatePassesCorrectKey verifies Install is called with the plugin key.
func TestCreatePassesCorrectKey(t *testing.T) {
	t.Parallel()

	var capturedKey string

	e := &external{client: &fake.MockPluginsClient{
		InstallFn: func(opt *sonar.PluginsInstallOptions) (*http.Response, error) {
			capturedKey = opt.Key

			return controllertest.Response(http.StatusOK), nil
		},
	}}

	_, err := e.Create(context.Background(), newPlugin(testPluginKey, ""))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if capturedKey != testPluginKey {
		t.Errorf("Install() called with key %q, want %q", capturedKey, testPluginKey)
	}
}

// TestUpdate tests the Update method.
func TestUpdate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Plugin
	}

	type want struct {
		o   managed.ExternalUpdate
		err error
	}

	emptyPending := func() (*sonar.PluginsPending, *http.Response, error) {
		return &sonar.PluginsPending{}, controllertest.Response(http.StatusOK), nil
	}

	cases := map[string]struct {
		client *fake.MockPluginsClient
		args   args
		want   want
	}{
		"EmptyExternalNameReturnsError": {
			client: &fake.MockPluginsClient{},
			args:   args{ctx: context.Background(), mg: newPlugin(testPluginKey, "")},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.New("cannot update SonarQube Plugin without external name"),
			},
		},
		"PendingAPIError": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return nil, nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errBoom, "cannot update SonarQube Plugin"),
			},
		},
		"AlreadyPendingUpdate": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{
						Updating: []sonar.PluginPendingUpdate{{Key: testPluginKey}},
					}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{
				o:   managed.ExternalUpdate{ConnectionDetails: managed.ConnectionDetails{}},
				err: nil,
			},
		},
		"UpdateAPIError": {
			client: &fake.MockPluginsClient{
				PendingFn: emptyPending,
				UpdateFn: func(_ *sonar.PluginsUpdateOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errBoom, "cannot update SonarQube Plugin"),
			},
		},
		"Success": {
			client: &fake.MockPluginsClient{
				PendingFn: emptyPending,
				UpdateFn: func(_ *sonar.PluginsUpdateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{
				o:   managed.ExternalUpdate{ConnectionDetails: managed.ConnectionDetails{}},
				err: nil,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Update(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Update() error -want +got:\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Update() result -want +got:\n%s", diff)
			}
		})
	}
}

// TestUpdatePassesExternalNameAsKey verifies Update is called with
// the external name.
func TestUpdatePassesExternalNameAsKey(t *testing.T) {
	t.Parallel()

	var capturedKey string

	e := &external{client: &fake.MockPluginsClient{
		PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
			return &sonar.PluginsPending{}, controllertest.Response(http.StatusOK), nil
		},
		UpdateFn: func(opt *sonar.PluginsUpdateOptions) (*http.Response, error) {
			capturedKey = opt.Key

			return controllertest.Response(http.StatusOK), nil
		},
	}}

	_, err := e.Update(context.Background(), newPlugin(testPluginKey, testPluginKey))
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if capturedKey != testPluginKey {
		t.Errorf("Update() called with key %q, want %q", capturedKey, testPluginKey)
	}
}

// TestDelete tests the Delete method.
func TestDelete(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Plugin
	}

	type want struct {
		o   managed.ExternalDelete
		err error
	}

	cases := map[string]struct {
		client *fake.MockPluginsClient
		args   args
		want   want
	}{
		"EmptyExternalNameIsNoOp": {
			client: &fake.MockPluginsClient{},
			args:   args{ctx: context.Background(), mg: newPlugin(testPluginKey, "")},
			want:   want{o: managed.ExternalDelete{}, err: nil},
		},
		"PendingAPIError": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return nil, nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: errors.Wrap(errBoom, errUninstallPlugin)},
		},
		"AlreadyPendingRemoval": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{
						Removing: []sonar.PluginPending{{Key: testPluginKey}},
					}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: nil},
		},
		"PendingInstallIsCancelled": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{
						Installing: []sonar.PluginPending{{Key: testPluginKey}},
					}, controllertest.Response(http.StatusOK), nil
				},
				CancelAllFn: func() (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: nil},
		},
		"PendingInstallCancelAPIError": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{
						Installing: []sonar.PluginPending{{Key: testPluginKey}},
					}, controllertest.Response(http.StatusOK), nil
				},
				CancelAllFn: func() (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: errors.Wrap(errBoom, errCancelPluginInstall)},
		},
		"PendingInstallAlongsideOtherOperationsIsNotCancelled": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{
						Installing: []sonar.PluginPending{{Key: testPluginKey}},
						Removing:   []sonar.PluginPending{{Key: "other"}},
					}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: errors.Errorf(errPluginInstallNotCancellable, testPluginKey)},
		},
		"UninstallAPIError": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{}, controllertest.Response(http.StatusOK), nil
				},
				UninstallFn: func(_ *sonar.PluginsUninstallOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: errors.Wrap(errBoom, errUninstallPlugin)},
		},
		"Success": {
			client: &fake.MockPluginsClient{
				PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
					return &sonar.PluginsPending{}, controllertest.Response(http.StatusOK), nil
				},
				UninstallFn: func(_ *sonar.PluginsUninstallOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPlugin(testPluginKey, testPluginKey)},
			want: want{o: managed.ExternalDelete{}, err: nil},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Delete(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Delete() error -want +got:\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Delete() result -want +got:\n%s", diff)
			}
		})
	}
}

// TestDeletePassesExternalNameAsKey verifies Uninstall is called
// with the external name.
func TestDeletePassesExternalNameAsKey(t *testing.T) {
	t.Parallel()

	var capturedKey string

	e := &external{client: &fake.MockPluginsClient{
		PendingFn: func() (*sonar.PluginsPending, *http.Response, error) {
			return &sonar.PluginsPending{}, controllertest.Response(http.StatusOK), nil
		},
		UninstallFn: func(opt *sonar.PluginsUninstallOptions) (*http.Response, error) {
			capturedKey = opt.Key

			return controllertest.Response(http.StatusOK), nil
		},
	}}

	_, err := e.Delete(context.Background(), newPlugin(testPluginKey, testPluginKey))
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if capturedKey != testPluginKey {
		t.Errorf("Delete() called with key %q, want %q", capturedKey, testPluginKey)
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
