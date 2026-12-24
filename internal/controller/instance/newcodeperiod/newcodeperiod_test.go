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

package newcodeperiod

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

const (
	// testUpdatedAt is a Unix epoch millisecond timestamp used in observations.
	testUpdatedAt int64 = 1700000000000
)

// Unlike many Kubernetes projects Crossplane does not use third party testing
// libraries, per the common Go test review comments. Crossplane encourages the
// use of table driven unit tests. The tests of the crossplane-runtime project
// are representative of the testing style Crossplane encourages.
//
// https://github.com/golang/go/wiki/TestComments
// https://github.com/crossplane/crossplane/blob/master/CONTRIBUTING.md#contributing-code

// newNewCodePeriod returns a NewCodePeriod with the given parameters.
func newNewCodePeriod(params v1alpha1.NewCodePeriodParameters) *v1alpha1.NewCodePeriod {
	return &v1alpha1.NewCodePeriod{
		ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
		Spec:       v1alpha1.NewCodePeriodSpec{ForProvider: params},
	}
}

// TestObserve tests the Observe method.
func TestObserve(t *testing.T) {
	t.Parallel()

	type want struct {
		o          managed.ExternalObservation
		err        error
		atProvider *v1alpha1.NewCodePeriodObservation
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		mg     *v1alpha1.NewCodePeriod
		want   want
	}{
		"DeletingReturnsNotExists": {
			client: &fake.MockNewCodePeriodsClient{},
			mg: &v1alpha1.NewCodePeriod{
				ObjectMeta: metav1.ObjectMeta{
					Name:              "test-new-code-period",
					DeletionTimestamp: &metav1.Time{Time: time.Now()},
				},
				Spec: v1alpha1.NewCodePeriodSpec{
					ForProvider: v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")},
				},
			},
			want: want{o: managed.ExternalObservation{ResourceExists: false}},
		},
		"ShowCallFails": {
			client: &fake.MockNewCodePeriodsClient{
				ShowFn: func(opt *sonar.NewCodePeriodsShowOptions) (*sonar.NewCodePeriodsShow, *http.Response, error) {
					return nil, nil, errors.New("api error")
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{
				o:   managed.ExternalObservation{},
				err: errors.Wrap(errors.New("api error"), "failed to get instance new code period"),
			},
		},
		"SuccessfulObserveUpToDate": {
			client: &fake.MockNewCodePeriodsClient{
				ShowFn: func(opt *sonar.NewCodePeriodsShowOptions) (*sonar.NewCodePeriodsShow, *http.Response, error) {
					return &sonar.NewCodePeriodsShow{
						Type:      "NUMBER_OF_DAYS",
						Value:     "30",
						Inherited: false,
						UpdatedAt: testUpdatedAt,
					}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{
				o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true},
				atProvider: &v1alpha1.NewCodePeriodObservation{
					Type:      "NUMBER_OF_DAYS",
					Value:     "30",
					Inherited: false,
					UpdatedAt: testUpdatedAt,
				},
			},
		},
		"SuccessfulObserveOutOfDate": {
			client: &fake.MockNewCodePeriodsClient{
				ShowFn: func(opt *sonar.NewCodePeriodsShowOptions) (*sonar.NewCodePeriodsShow, *http.Response, error) {
					return &sonar.NewCodePeriodsShow{
						Type:      "NUMBER_OF_DAYS",
						Value:     "60",
						Inherited: false,
						UpdatedAt: testUpdatedAt,
					}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{
				o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false},
				atProvider: &v1alpha1.NewCodePeriodObservation{
					Type:      "NUMBER_OF_DAYS",
					Value:     "60",
					Inherited: false,
					UpdatedAt: testUpdatedAt,
				},
			},
		},
		"SuccessfulObservePreviousVersionNilValue": {
			client: &fake.MockNewCodePeriodsClient{
				ShowFn: func(opt *sonar.NewCodePeriodsShowOptions) (*sonar.NewCodePeriodsShow, *http.Response, error) {
					return &sonar.NewCodePeriodsShow{
						Type:      "PREVIOUS_VERSION",
						Value:     "",
						Inherited: false,
						UpdatedAt: testUpdatedAt,
					}, controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "PREVIOUS_VERSION"}),
			want: want{
				o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true},
				atProvider: &v1alpha1.NewCodePeriodObservation{
					Type:      "PREVIOUS_VERSION",
					Value:     "",
					Inherited: false,
					UpdatedAt: testUpdatedAt,
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Observe(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Observe", tc.want.err, err)
			controllertest.CheckDiff(t, "Observe()", tc.want.o, got)

			if tc.want.atProvider != nil {
				ncp := tc.mg

				controllertest.CheckDiff(t, "Observe() AtProvider", *tc.want.atProvider, ncp.Status.AtProvider)
			}
		})
	}
}

// TestCreate tests the Create method.
func TestCreate(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalCreation
		err error
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		mg     *v1alpha1.NewCodePeriod
		want   want
	}{
		"SetFails": {
			client: &fake.MockNewCodePeriodsClient{
				SetFn: func(opt *sonar.NewCodePeriodsSetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errors.New("api error"), "failed to set instance new code period"),
			},
		},
		"SuccessfulCreate": {
			client: &fake.MockNewCodePeriodsClient{
				SetFn: func(opt *sonar.NewCodePeriodsSetOptions) (*http.Response, error) {
					if opt.Project != "" {
						return nil, errors.New("expected project to be empty")
					}

					if opt.Branch != "" {
						return nil, errors.New("expected branch to be empty")
					}

					if opt.Type != "NUMBER_OF_DAYS" {
						return nil, errors.New("unexpected type: " + opt.Type)
					}

					if opt.Value != "30" {
						return nil, errors.New("unexpected value: " + opt.Value)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{o: managed.ExternalCreation{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Create(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Create", tc.want.err, err)
			controllertest.CheckDiff(t, "Create()", tc.want.o, got)
		})
	}
}

// TestUpdate tests the Update method.
func TestUpdate(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalUpdate
		err error
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		mg     *v1alpha1.NewCodePeriod
		want   want
	}{
		"SetFails": {
			client: &fake.MockNewCodePeriodsClient{
				SetFn: func(opt *sonar.NewCodePeriodsSetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errors.New("api error"), "failed to update instance new code period"),
			},
		},
		"SuccessfulUpdate": {
			client: &fake.MockNewCodePeriodsClient{
				SetFn: func(opt *sonar.NewCodePeriodsSetOptions) (*http.Response, error) {
					if opt.Project != "" {
						return nil, errors.New("expected project to be empty")
					}

					if opt.Branch != "" {
						return nil, errors.New("expected branch to be empty")
					}

					if opt.Type != "NUMBER_OF_DAYS" {
						return nil, errors.New("unexpected type: " + opt.Type)
					}

					if opt.Value != "30" {
						return nil, errors.New("unexpected value: " + opt.Value)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{o: managed.ExternalUpdate{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Update(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Update", tc.want.err, err)
			controllertest.CheckDiff(t, "Update()", tc.want.o, got)
		})
	}
}

// TestDelete tests the Delete method.
func TestDelete(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalDelete
		err error
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		mg     *v1alpha1.NewCodePeriod
		want   want
	}{
		"UnsetFails": {
			client: &fake.MockNewCodePeriodsClient{
				UnsetFn: func(opt *sonar.NewCodePeriodsUnsetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			mg: newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{
				o:   managed.ExternalDelete{},
				err: errors.Wrap(errors.New("api error"), "failed to unset instance new code period"),
			},
		},
		"SuccessfulDelete": {
			client: &fake.MockNewCodePeriodsClient{
				UnsetFn: func(opt *sonar.NewCodePeriodsUnsetOptions) (*http.Response, error) {
					if opt.Project != "" {
						return nil, errors.New("expected project to be empty")
					}

					if opt.Branch != "" {
						return nil, errors.New("expected branch to be empty")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   newNewCodePeriod(v1alpha1.NewCodePeriodParameters{Type: "NUMBER_OF_DAYS", Value: new("30")}),
			want: want{o: managed.ExternalDelete{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Delete(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Delete", tc.want.err, err)
			controllertest.CheckDiff(t, "Delete()", tc.want.o, got)
		})
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
