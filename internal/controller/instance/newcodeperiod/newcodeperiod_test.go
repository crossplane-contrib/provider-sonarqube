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
	"github.com/google/go-cmp/cmp"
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

// errComparer compares error messages for testing.
func errComparer(a, b error) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	return a.Error() == b.Error()
}

// TestObserve tests the Observe method.
func TestObserve(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.NewCodePeriod
	}

	type want struct {
		o          managed.ExternalObservation
		err        error
		atProvider *v1alpha1.NewCodePeriodObservation
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		args   args
		want   want
	}{
		"DeletingReturnsNotExists": {
			client: &fake.MockNewCodePeriodsClient{},
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{
						Name:              "test-new-code-period",
						DeletionTimestamp: &metav1.Time{Time: time.Now()},
					},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
			want: want{
				o:   managed.ExternalObservation{ResourceExists: false},
				err: nil,
			},
		},
		"ShowCallFails": {
			client: &fake.MockNewCodePeriodsClient{
				ShowFn: func(opt *sonar.NewCodePeriodsShowOptions) (*sonar.NewCodePeriodsShow, *http.Response, error) {
					return nil, nil, errors.New("api error")
				},
			},
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{
						Name: "test-new-code-period",
					},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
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
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{
						Name: "test-new-code-period",
					},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:   true,
					ResourceUpToDate: true,
				},
				err: nil,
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
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{
						Name: "test-new-code-period",
					},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:   true,
					ResourceUpToDate: false,
				},
				err: nil,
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
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{
						Name: "test-new-code-period",
					},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type: "PREVIOUS_VERSION",
						},
					},
				},
			},
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:   true,
					ResourceUpToDate: true,
				},
				err: nil,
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
			got, err := e.Observe(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, cmp.Comparer(errComparer)); diff != "" {
				t.Errorf("Observe() error mismatch (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Observe() mismatch (-want +got):\n%s", diff)
			}

			if tc.want.atProvider != nil {
				ncp := tc.args.mg

				if diff := cmp.Diff(*tc.want.atProvider, ncp.Status.AtProvider); diff != "" {
					t.Errorf("Observe() AtProvider mismatch (-want +got):\n%s", diff)
				}
			}
		})
	}
}

// TestCreate tests the Create method.
func TestCreate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.NewCodePeriod
	}

	type want struct {
		o   managed.ExternalCreation
		err error
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		args   args
		want   want
	}{
		"SetFails": {
			client: &fake.MockNewCodePeriodsClient{
				SetFn: func(opt *sonar.NewCodePeriodsSetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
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
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
			want: want{
				o:   managed.ExternalCreation{},
				err: nil,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Create(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, cmp.Comparer(errComparer)); diff != "" {
				t.Errorf("Create() error mismatch (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Create() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestUpdate tests the Update method.
func TestUpdate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.NewCodePeriod
	}

	type want struct {
		o   managed.ExternalUpdate
		err error
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		args   args
		want   want
	}{
		"SetFails": {
			client: &fake.MockNewCodePeriodsClient{
				SetFn: func(opt *sonar.NewCodePeriodsSetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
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
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
			want: want{
				o:   managed.ExternalUpdate{},
				err: nil,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Update(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, cmp.Comparer(errComparer)); diff != "" {
				t.Errorf("Update() error mismatch (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Update() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestDelete tests the Delete method.
func TestDelete(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.NewCodePeriod
	}

	type want struct {
		o   managed.ExternalDelete
		err error
	}

	cases := map[string]struct {
		client *fake.MockNewCodePeriodsClient
		args   args
		want   want
	}{
		"UnsetFails": {
			client: &fake.MockNewCodePeriodsClient{
				UnsetFn: func(opt *sonar.NewCodePeriodsUnsetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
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
			args: args{
				ctx: context.Background(),
				mg: &v1alpha1.NewCodePeriod{
					ObjectMeta: metav1.ObjectMeta{Name: "test-new-code-period"},
					Spec: v1alpha1.NewCodePeriodSpec{
						ForProvider: v1alpha1.NewCodePeriodParameters{
							Type:  "NUMBER_OF_DAYS",
							Value: new("30"),
						},
					},
				},
			},
			want: want{
				o:   managed.ExternalDelete{},
				err: nil,
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{newCodePeriodsClient: tc.client}
			got, err := e.Delete(tc.args.ctx, tc.args.mg)

			if diff := cmp.Diff(tc.want.err, err, cmp.Comparer(errComparer)); diff != "" {
				t.Errorf("Delete() error mismatch (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Errorf("Delete() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
