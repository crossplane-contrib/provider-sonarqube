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

package portfolio

import (
	"context"
	"net/http"
	"reflect"
	"strings"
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
	// testPortfolioKey is the portfolio key used across tests.
	testPortfolioKey = "my-portfolio"
	// testPortfolioName is the portfolio name used across tests.
	testPortfolioName = "My Portfolio"
)

// errBoom is a generic test error.
var errBoom = errors.New("boom")

// newPortfolio builds a Portfolio resource with the given key and
// optional external name.
func newPortfolio(key, name, externalName string) *v1alpha1.Portfolio {
	p := &v1alpha1.Portfolio{
		ObjectMeta: metav1.ObjectMeta{Name: "test-portfolio"},
		Spec: v1alpha1.PortfolioSpec{
			ForProvider: v1alpha1.PortfolioParameters{
				Key:        key,
				Name:       name,
				Visibility: "public",
			},
		},
	}
	if externalName != "" {
		meta.SetExternalName(p, externalName)
	}

	return p
}

// newPortfolioWithMode builds a Portfolio with the given selection
// mode settings.
func newPortfolioWithMode(key, name, externalName, mode, regexp, tags, branch string) *v1alpha1.Portfolio {
	p := newPortfolio(key, name, externalName)
	p.Spec.ForProvider.SelectionMode = mode
	p.Spec.ForProvider.Regexp = regexp
	p.Spec.ForProvider.Tags = tags
	p.Spec.ForProvider.Branch = branch

	return p
}

// TestObserve tests the Observe method.
func TestObserve(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Portfolio
	}

	type want struct {
		o   managed.ExternalObservation
		err error
	}

	cases := map[string]struct {
		client *fake.MockPortfoliosClient
		args   args
		want   want
	}{
		"EmptyExternalNameReturnsNotExists": {
			client: &fake.MockPortfoliosClient{},
			args:   args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, "")},
			want: want{
				o:   managed.ExternalObservation{ResourceExists: false},
				err: nil,
			},
		},
		"ShowNotFoundReturnsNotExists": {
			client: &fake.MockPortfoliosClient{
				ShowFn: func(_ *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
					return nil, controllertest.Response(http.StatusNotFound), errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalObservation{ResourceExists: false},
				err: nil,
			},
		},
		"ShowAPIError": {
			client: &fake.MockPortfoliosClient{
				ShowFn: func(_ *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
					return nil, controllertest.Response(http.StatusOK), errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalObservation{},
				err: errors.Wrap(errBoom, errObservePortfolio),
			},
		},
		"ExistsAndUpToDate": {
			client: &fake.MockPortfoliosClient{
				ShowFn: func(_ *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
					return &sonar.ViewDetails{Key: testPortfolioKey,
						Name:          testPortfolioName,
						Visibility:    "public",
						SelectionMode: selectionModeNone}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        true,
					ResourceLateInitialized: false,
					ConnectionDetails:       managed.ConnectionDetails{},
				},
				err: nil,
			},
		},
		"ParentShowAPIError": {
			client: &fake.MockPortfoliosClient{
				ShowFn: func(opt *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
					if opt.Key == testParentKey {
						return nil, controllertest.Response(http.StatusOK), errBoom
					}

					return newPortfolioDetails(testPortfolioName), controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newSubPortfolio(testParentKey)},
			want: want{
				o:   managed.ExternalObservation{},
				err: errors.Wrapf(errBoom, errObserveParent, testParentKey),
			},
		},
		"ParentUpToDate": {
			client: &fake.MockPortfoliosClient{
				ShowFn: showWithParent(testParentKey), //nolint:bodyclose // fake responses have no body
			},
			args: args{ctx: context.Background(), mg: newSubPortfolio(testParentKey)},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:    true,
					ResourceUpToDate:  true,
					ConnectionDetails: managed.ConnectionDetails{},
				},
			},
		},
		"ParentNotFound": {
			client: &fake.MockPortfoliosClient{
				ShowFn: showWithParent(testParentKey), //nolint:bodyclose // fake responses have no body
			},
			args: args{ctx: context.Background(), mg: newSubPortfolio("missing-parent")},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:    true,
					ResourceUpToDate:  false,
					ConnectionDetails: managed.ConnectionDetails{},
				},
			},
		},
		"UnderAnotherParent": {
			client: &fake.MockPortfoliosClient{
				ShowFn: showWithParent(testParentKey), //nolint:bodyclose // fake responses have no body
			},
			args: args{ctx: context.Background(), mg: newSubPortfolio("other-parent")},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:    true,
					ResourceUpToDate:  false,
					ConnectionDetails: managed.ConnectionDetails{},
				},
			},
		},
		"ExistsAndNotUpToDate": {
			client: &fake.MockPortfoliosClient{
				ShowFn: func(_ *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
					return &sonar.ViewDetails{Key: testPortfolioKey,
						Name:          "Old Name",
						Visibility:    "public",
						SelectionMode: selectionModeNone}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        false,
					ResourceLateInitialized: false,
					ConnectionDetails:       managed.ConnectionDetails{},
				},
				err: nil,
			},
		},
	}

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

// testParentKey is the parent portfolio key used across tests.
const testParentKey = "parent-portfolio"

// newPortfolioDetails returns the details of the test portfolio with the
// given name.
func newPortfolioDetails(name string) *sonar.ViewDetails {
	return &sonar.ViewDetails{Key: testPortfolioKey,
		Name:          name,
		Qualifier:     "SVW",
		SelectionMode: selectionModeNone}
}

// newSubPortfolio builds a Portfolio under the given parent.
func newSubPortfolio(parent string) *v1alpha1.Portfolio {
	p := newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)
	p.Spec.ForProvider.Parent = &parent

	return p
}

// showWithParent returns a Show function serving the test portfolio
// as a sub-portfolio of parent, and returning 404 for any other portfolio.
func showWithParent(parent string) func(opt *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
	return func(opt *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
		switch opt.Key {
		case testPortfolioKey:
			return newPortfolioDetails(testPortfolioName), controllertest.Response(http.StatusOK), nil
		case parent:
			return &sonar.ViewDetails{
				Key: parent, Qualifier: "VW",
				SubViews: []sonar.View{{Key: testPortfolioKey, Qualifier: "SVW"}},
			}, controllertest.Response(http.StatusOK), nil
		case "other-parent":
			return &sonar.ViewDetails{Key: opt.Key, Qualifier: "VW"}, controllertest.Response(http.StatusOK), nil
		default:
			return nil, controllertest.Response(http.StatusNotFound), errBoom
		}
	}
}

// TestCreate tests the Create method.
func TestCreate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Portfolio
	}

	type want struct {
		o            managed.ExternalCreation
		err          error
		externalName string
	}

	okNoneMode := func(_ *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
		return controllertest.Response(http.StatusOK), nil
	}

	cases := map[string]struct {
		client *fake.MockPortfoliosClient
		args   args
		want   want
	}{
		"CreateAPIError": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, "")},
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errBoom, errCreatePortfolio),
			},
		},
		"SetSelectionModeError": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetNoneModeFn: func(_ *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, "")},
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errors.Wrap(errBoom, "cannot set NONE selection mode"), errSetSelectionMode),
			},
		},
		"SuccessNONEMode": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetNoneModeFn: okNoneMode,
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, "")},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPortfolioKey,
			},
		},
		"SuccessMANUALMode": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetManualModeFn: func(_ *sonar.ViewsSetManualModeOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolioWithMode(testPortfolioKey, testPortfolioName, "", selectionModeManual, "", "", "")},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPortfolioKey,
			},
		},
		"SuccessREGEXPMode": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetRegexpModeFn: func(_ *sonar.ViewsSetRegexpModeOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolioWithMode(testPortfolioKey, testPortfolioName, "", selectionModeRegexp, ".*", "", "main")},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPortfolioKey,
			},
		},
		"SuccessREMAININGMode": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetRemainingProjectsModeFn: func(_ *sonar.ViewsSetRemainingProjectsModeOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolioWithMode(testPortfolioKey, testPortfolioName, "", selectionModeRemaining, "", "", "")},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPortfolioKey,
			},
		},
		"SuccessSubPortfolio": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(opt *sonar.ViewsCreateOptions) (*http.Response, error) {
					if opt.Parent != testParentKey || opt.Visibility != "" {
						return nil, errors.Errorf("unexpected create options %+v", opt)
					}

					return controllertest.Response(http.StatusOK), nil
				},
				SetNoneModeFn: okNoneMode,
			},
			args: args{ctx: context.Background(), mg: newSubPortfolio(testParentKey)},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPortfolioKey,
			},
		},
		"SuccessTAGSMode": {
			client: &fake.MockPortfoliosClient{
				CreateFn: func(_ *sonar.ViewsCreateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetTagsModeFn: func(_ *sonar.ViewsSetTagsModeOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolioWithMode(testPortfolioKey, testPortfolioName, "", selectionModeTags, "", "java,go", "")},
			want: want{
				o:            managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}},
				err:          nil,
				externalName: testPortfolioKey,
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
				if gotName := meta.GetExternalName(p); gotName != tc.want.externalName {
					t.Errorf("Create() external name = %q, want %q", gotName, tc.want.externalName)
				}
			}
		})
	}
}

// TestUpdate tests the Update method.
func TestUpdate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Portfolio
	}

	type want struct {
		o   managed.ExternalUpdate
		err error
	}

	okNoneMode := func(_ *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
		return controllertest.Response(http.StatusOK), nil
	}

	cases := map[string]struct {
		client *fake.MockPortfoliosClient
		args   args
		want   want
	}{
		"EmptyExternalNameReturnsError": {
			client: &fake.MockPortfoliosClient{},
			args:   args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, "")},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Errorf(errExternalNameNotSet, "test-portfolio"),
			},
		},
		"UpdateAPIError": {
			client: &fake.MockPortfoliosClient{
				UpdateFn: func(_ *sonar.ViewsUpdateOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errBoom, errUpdatePortfolio),
			},
		},
		"SetSelectionModeError": {
			client: &fake.MockPortfoliosClient{
				UpdateFn: func(_ *sonar.ViewsUpdateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetNoneModeFn: func(_ *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errors.Wrap(errBoom, "cannot set NONE selection mode"), errSetSelectionMode),
			},
		},
		"Success": {
			client: &fake.MockPortfoliosClient{
				UpdateFn: func(_ *sonar.ViewsUpdateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
				SetNoneModeFn: okNoneMode,
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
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

// TestDelete tests the Delete method.
func TestDelete(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Portfolio
	}

	type want struct {
		o   managed.ExternalDelete
		err error
	}

	cases := map[string]struct {
		client *fake.MockPortfoliosClient
		args   args
		want   want
	}{
		"EmptyExternalNameReturnsNil": {
			client: &fake.MockPortfoliosClient{},
			args:   args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, "")},
			want:   want{o: managed.ExternalDelete{}, err: nil},
		},
		"DeleteAPIError": {
			client: &fake.MockPortfoliosClient{
				DeleteFn: func(_ *sonar.ViewsDeleteOptions) (*http.Response, error) {
					return nil, errBoom
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalDelete{},
				err: errors.Wrap(errBoom, errDeletePortfolio),
			},
		},
		"NotFoundIsDeleted": {
			client: &fake.MockPortfoliosClient{
				DeleteFn: func(_ *sonar.ViewsDeleteOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusNotFound), errBoom //nolint:nilnil // SonarQube returns the 404 response alongside the error
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalDelete{},
				err: nil,
			},
		},
		"Success": {
			client: &fake.MockPortfoliosClient{
				DeleteFn: func(_ *sonar.ViewsDeleteOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newPortfolio(testPortfolioKey, testPortfolioName, testPortfolioKey)},
			want: want{
				o:   managed.ExternalDelete{},
				err: nil,
			},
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

// TestSetSelectionModePassesCorrectOptions verifies setSelectionMode
// passes the right options per mode.
func TestSetSelectionModePassesCorrectOptions(t *testing.T) {
	t.Parallel()

	t.Run("NONEMode", func(t *testing.T) {
		t.Parallel()

		var captured string

		e := &external{client: &fake.MockPortfoliosClient{
			SetNoneModeFn: func(opt *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
				captured = opt.Portfolio

				return controllertest.Response(http.StatusOK), nil
			},
		}}

		spec := &v1alpha1.PortfolioParameters{SelectionMode: selectionModeNone}

		err := e.setSelectionMode(context.Background(), testPortfolioKey, spec)
		if err != nil {
			t.Fatalf("setSelectionMode() error = %v", err)
		}

		if captured != testPortfolioKey {
			t.Errorf("SetNoneMode() called with portfolio %q, want %q", captured, testPortfolioKey)
		}
	})

	t.Run("REGEXPMode", func(t *testing.T) {
		t.Parallel()

		var capturedRegexp, capturedBranch string

		e := &external{client: &fake.MockPortfoliosClient{
			SetRegexpModeFn: func(opt *sonar.ViewsSetRegexpModeOptions) (*http.Response, error) {
				capturedRegexp = opt.Regexp
				capturedBranch = opt.Branch

				return controllertest.Response(http.StatusOK), nil
			},
		}}

		spec := &v1alpha1.PortfolioParameters{SelectionMode: selectionModeRegexp, Regexp: ".*-service", Branch: "main"}

		err := e.setSelectionMode(context.Background(), testPortfolioKey, spec)
		if err != nil {
			t.Fatalf("setSelectionMode() error = %v", err)
		}

		if capturedRegexp != ".*-service" {
			t.Errorf("SetRegexpMode() Regexp = %q, want %q", capturedRegexp, ".*-service")
		}

		if capturedBranch != "main" {
			t.Errorf("SetRegexpMode() Branch = %q, want %q", capturedBranch, "main")
		}
	})

	t.Run("TAGSMode", func(t *testing.T) {
		t.Parallel()

		var capturedTags []string

		e := &external{client: &fake.MockPortfoliosClient{
			SetTagsModeFn: func(opt *sonar.ViewsSetTagsModeOptions) (*http.Response, error) {
				capturedTags = opt.Tags

				return controllertest.Response(http.StatusOK), nil
			},
		}}

		spec := &v1alpha1.PortfolioParameters{SelectionMode: selectionModeTags, Tags: "java,go"}

		err := e.setSelectionMode(context.Background(), testPortfolioKey, spec)
		if err != nil {
			t.Fatalf("setSelectionMode() error = %v", err)
		}

		if want := []string{"java", "go"}; !reflect.DeepEqual(capturedTags, want) {
			t.Errorf("SetTagsMode() Tags = %q, want %q", capturedTags, want)
		}
	})

	t.Run("EmptyModeDefaultsToNONE", func(t *testing.T) {
		t.Parallel()

		called := false

		e := &external{client: &fake.MockPortfoliosClient{
			SetNoneModeFn: func(_ *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
				called = true

				return controllertest.Response(http.StatusOK), nil
			},
		}}

		spec := &v1alpha1.PortfolioParameters{SelectionMode: ""}

		err := e.setSelectionMode(context.Background(), testPortfolioKey, spec)
		if err != nil {
			t.Fatalf("setSelectionMode() error = %v", err)
		}

		if !called {
			t.Error("setSelectionMode() with empty mode did not call SetNoneMode")
		}
	})

	t.Run("UnknownModeReturnsNil", func(t *testing.T) {
		t.Parallel()

		e := &external{client: &fake.MockPortfoliosClient{}}

		spec := &v1alpha1.PortfolioParameters{SelectionMode: "UNKNOWN_MODE"}

		err := e.setSelectionMode(context.Background(), testPortfolioKey, spec)
		if err != nil {
			t.Errorf("setSelectionMode() with unknown mode error = %v, want nil", err)
		}
	})
}

// recordingPortfoliosClient returns a MockPortfoliosClient accepting every
// membership, move and selection mode call, recording them in calls. The
// call named fail returns errBoom instead.
func recordingPortfoliosClient(calls *[]string, fail string) *fake.MockPortfoliosClient {
	record := func(call string) (*http.Response, error) {
		*calls = append(*calls, call)
		if strings.HasPrefix(call, fail+" ") || call == fail {
			return nil, errBoom
		}

		return controllertest.Response(http.StatusOK), nil
	}

	return &fake.MockPortfoliosClient{
		UpdateFn: func(_ *sonar.ViewsUpdateOptions) (*http.Response, error) {
			return record("Update")
		},
		MoveFn: func(opt *sonar.ViewsMoveOptions) (*http.Response, error) {
			return record("Move " + opt.Key + " " + opt.Destination)
		},
		SetManualModeFn: func(_ *sonar.ViewsSetManualModeOptions) (*http.Response, error) {
			return record("SetManualMode")
		},
		SetNoneModeFn: func(_ *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
			return record("SetNoneMode")
		},
		AddProjectFn: func(opt *sonar.ViewsAddProjectOptions) (*http.Response, error) {
			return record("AddProject " + opt.Project)
		},
		RemoveProjectFn: func(opt *sonar.ViewsRemoveProjectOptions) (*http.Response, error) {
			return record("RemoveProject " + opt.Project)
		},
		AddProjectBranchFn: func(opt *sonar.ViewsAddProjectBranchOptions) (*http.Response, error) {
			return record("AddProjectBranch " + opt.Project + " " + opt.Branch)
		},
		RemoveProjectBranchFn: func(opt *sonar.ViewsRemoveProjectBranchOptions) (*http.Response, error) {
			return record("RemoveProjectBranch " + opt.Project + " " + opt.Branch)
		},
		AddApplicationFn: func(opt *sonar.ViewsAddApplicationOptions) (*http.Response, error) {
			return record("AddApplication " + opt.Application)
		},
		RemoveApplicationFn: func(opt *sonar.ViewsRemoveApplicationOptions) (*http.Response, error) {
			return record("RemoveApplication " + opt.Application)
		},
		AddApplicationBranchFn: func(opt *sonar.ViewsAddApplicationBranchOptions) (*http.Response, error) {
			return record("AddApplicationBranch " + opt.Application + " " + opt.Branch)
		},
		RemoveApplicationBranchFn: func(opt *sonar.ViewsRemoveApplicationBranchOptions) (*http.Response, error) {
			return record("RemoveApplicationBranch " + opt.Application + " " + opt.Branch)
		},
		AddPortfolioFn: func(opt *sonar.ViewsAddPortfolioOptions) (*http.Response, error) {
			return record("AddPortfolio " + opt.Reference)
		},
		RemovePortfolioFn: func(opt *sonar.ViewsRemovePortfolioOptions) (*http.Response, error) {
			return record("RemovePortfolio " + opt.Reference)
		},
	}
}

// newManualPortfolio builds an observed MANUAL Portfolio with drifted
// parent, projects, applications and referenced portfolios.
func newManualPortfolio() *v1alpha1.Portfolio {
	p := newSubPortfolio(testParentKey)
	p.Spec.ForProvider.SelectionMode = selectionModeManual
	p.Spec.ForProvider.Projects = &[]v1alpha1.PortfolioProjectParameters{
		{Key: new("project-new"), Branches: []string{"dev"}},
		{Key: new("project-kept"), Branches: []string{"dev"}},
	}
	p.Spec.ForProvider.Applications = &[]v1alpha1.PortfolioApplicationParameters{
		{Key: new("app-new")},
		{Key: new("app-kept"), Branches: []string{"release"}},
	}
	p.Spec.ForProvider.SubPortfolios = &[]string{"ref-new"}
	p.Status.AtProvider = v1alpha1.PortfolioObservation{
		Name:          testPortfolioName,
		SelectionMode: selectionModeManual,
		Projects: []v1alpha1.PortfolioMemberObservation{
			{Key: "project-kept", Branches: []string{"main"}},
			{Key: "project-old"},
		},
		Applications: []v1alpha1.PortfolioMemberObservation{
			{Key: "app-kept", Branches: []string{"main"}},
			{Key: "app-old"},
		},
		SubPortfolios: []string{"ref-old"},
	}

	return p
}

// TestUpdateReconcilesMembers verifies Update moves the portfolio under its
// parent and reconciles its members, in order, without setting the MANUAL
// selection mode again.
func TestUpdateReconcilesMembers(t *testing.T) {
	t.Parallel()

	var calls []string

	e := &external{client: recordingPortfoliosClient(&calls, "")}

	_, err := e.Update(context.Background(), newManualPortfolio())
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}

	want := []string{
		"Update",
		"Move " + testPortfolioKey + " " + testParentKey,
		"AddProject project-new",
		"AddProjectBranch project-kept dev",
		"AddProjectBranch project-new dev",
		"RemoveProjectBranch project-kept main",
		"RemoveProject project-old",
		"AddApplication app-new",
		"AddApplicationBranch app-kept release",
		"RemoveApplicationBranch app-kept main",
		"RemoveApplication app-old",
		"AddPortfolio ref-new",
		"RemovePortfolio ref-old",
	}
	if diff := cmp.Diff(want, calls); diff != "" {
		t.Errorf("Update() calls -want +got:\n%s", diff)
	}
}

// TestUpdateSetsManualMode verifies Update sets the MANUAL selection mode
// when the portfolio is in another mode.
func TestUpdateSetsManualMode(t *testing.T) {
	t.Parallel()

	var calls []string

	p := newPortfolioWithMode(testPortfolioKey, testPortfolioName, testPortfolioKey, selectionModeManual, "", "", "")
	p.Status.AtProvider.SelectionMode = selectionModeNone

	e := &external{client: recordingPortfoliosClient(&calls, "")}

	_, err := e.Update(context.Background(), p)
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}

	if diff := cmp.Diff([]string{"Update", "SetManualMode"}, calls); diff != "" {
		t.Errorf("Update() calls -want +got:\n%s", diff)
	}
}

// TestUpdateMemberErrors verifies Update reports the failing member call.
func TestUpdateMemberErrors(t *testing.T) {
	t.Parallel()

	cases := map[string]error{
		"Move":                    errors.Wrapf(errBoom, errMovePortfolio, testParentKey),
		"AddProject":              errors.Wrapf(errBoom, errAddProject, "project-new"),
		"AddProjectBranch":        errors.Wrapf(errBoom, errAddProjectBranch, "dev", "project-kept"),
		"RemoveProjectBranch":     errors.Wrapf(errBoom, errRemoveProjectBranch, "main", "project-kept"),
		"RemoveProject":           errors.Wrapf(errBoom, errRemoveProject, "project-old"),
		"AddApplication":          errors.Wrapf(errBoom, errAddApplication, "app-new"),
		"AddApplicationBranch":    errors.Wrapf(errBoom, errAddApplicationBranch, "release", "app-kept"),
		"RemoveApplicationBranch": errors.Wrapf(errBoom, errRemoveApplicationBranch, "main", "app-kept"),
		"RemoveApplication":       errors.Wrapf(errBoom, errRemoveApplication, "app-old"),
		"AddPortfolio":            errors.Wrapf(errBoom, errAddSubPortfolio, "ref-new"),
		"RemovePortfolio":         errors.Wrapf(errBoom, errRemoveSubPortfolio, "ref-old"),
	}

	for fail, want := range cases {
		t.Run(fail, func(t *testing.T) {
			t.Parallel()

			var calls []string

			e := &external{client: recordingPortfoliosClient(&calls, fail)}

			_, err := e.Update(context.Background(), newManualPortfolio())
			if diff := cmp.Diff(want, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("Update() error -want +got:\n%s", diff)
			}
		})
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
