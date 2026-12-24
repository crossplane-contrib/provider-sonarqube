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

package qualitygate

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

const (
	// myQualityGateName is a test quality gate name.
	myQualityGateName = "my-sonar-gate"
	// myConditionID is a test condition ID.
	myConditionID = "cond-id-123"
)

// Unlike many Kubernetes projects Crossplane does not use third party testing
// libraries, per the common Go test review comments. Crossplane encourages the
// use of table driven unit tests. The tests of the crossplane-runtime project
// are representative of the testing style Crossplane encourages.
//
// https://github.com/golang/go/wiki/TestComments
// https://github.com/crossplane/crossplane/blob/master/CONTRIBUTING.md#contributing-code

// newQualityGate returns a QualityGate with the given parameters.
func newQualityGate(params v1alpha1.QualityGateParameters) *v1alpha1.QualityGate {
	return &v1alpha1.QualityGate{
		ObjectMeta: metav1.ObjectMeta{Name: "test-gate"},
		Spec:       v1alpha1.QualityGateSpec{ForProvider: params},
	}
}

// TestObserve tests the Observe method.
func TestObserve(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalObservation
		err error
	}

	cases := map[string]struct {
		client *fake.MockQualityGatesClient
		mg     *v1alpha1.QualityGate
		want   want
	}{
		"EmptyExternalNameReturnsNotExists": {
			client: &fake.MockQualityGatesClient{},
			mg:     newQualityGate(v1alpha1.QualityGateParameters{}),
			want:   want{o: managed.ExternalObservation{ResourceExists: false}},
		},
		"ShowNotFoundReturnsNotExists": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return nil, &http.Response{StatusCode: http.StatusNotFound}, errors.New("not found")
				},
			},
			mg:   controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{})),
			want: want{o: managed.ExternalObservation{ResourceExists: false}},
		},
		"ShowFailsReturnsError": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return nil, &http.Response{StatusCode: http.StatusInternalServerError}, errors.New("api error")
				},
			},
			mg:   controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{})),
			want: want{err: errors.Wrap(errors.New("api error"), errObserveQualityGate)},
		},
		"SuccessfulObserveResourceExists": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "test-gate",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  false,
						Conditions: []sonar.QualityGateCondition{},
						Actions:    sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:    "test-gate",
				Default: new(false), // explicitly set to match observation and avoid late initialization
			})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        true,
					ResourceLateInitialized: false,
				},
			},
		},
		"ResourceNotUpToDateWhenNamesDiffer": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "different-name",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  false,
						Conditions: []sonar.QualityGateCondition{},
						Actions:    sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:    "test-gate",
				Default: new(false), // explicitly set to match observation and avoid late initialization
			})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        false,
					ResourceLateInitialized: false,
				},
			},
		},
		"LateInitializeDefault": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "test-gate",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  true,
						Conditions: []sonar.QualityGateCondition{},
						Actions:    sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{Name: "test-gate", Default: nil})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        true,
					ResourceLateInitialized: true,
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityGatesClient: tc.client}
			got, err := e.Observe(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Observe", tc.want.err, err)
			controllertest.CheckDiff(t, "Observe()", tc.want.o, got)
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
		client *fake.MockQualityGatesClient
		mg     *v1alpha1.QualityGate
		want   want
	}{
		"CreateFails": {
			client: &fake.MockQualityGatesClient{
				CreateFn: func(opt *sonar.QualitygatesCreateOptions) (*sonar.QualitygatesCreate, *http.Response, error) {
					return nil, nil, errors.New("create error")
				},
			},
			mg: newQualityGate(v1alpha1.QualityGateParameters{Name: "test-gate"}),
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errors.New("create error"), errCreateQualityGate),
			},
		},
		"SuccessfulCreate": {
			client: &fake.MockQualityGatesClient{
				CreateFn: func(opt *sonar.QualitygatesCreateOptions) (*sonar.QualitygatesCreate, *http.Response, error) {
					return &sonar.QualitygatesCreate{Name: opt.Name}, nil, nil
				},
			},
			mg:   newQualityGate(v1alpha1.QualityGateParameters{Name: "test-gate"}),
			want: want{o: managed.ExternalCreation{}},
		},
		"ExternalNameSetToSonarQubeName": {
			client: &fake.MockQualityGatesClient{
				CreateFn: func(opt *sonar.QualitygatesCreateOptions) (*sonar.QualitygatesCreate, *http.Response, error) {
					return &sonar.QualitygatesCreate{Name: "MySonarQubeGateName"}, nil, nil
				},
			},
			mg: &v1alpha1.QualityGate{
				ObjectMeta: metav1.ObjectMeta{Name: "k8s-resource-name"},
				Spec: v1alpha1.QualityGateSpec{
					ForProvider: v1alpha1.QualityGateParameters{Name: "MySonarQubeGateName"},
				},
			},
			want: want{o: managed.ExternalCreation{}},
		},
		"CreateWithDefaultTrue": {
			client: &fake.MockQualityGatesClient{
				CreateFn: func(opt *sonar.QualitygatesCreateOptions) (*sonar.QualitygatesCreate, *http.Response, error) {
					return &sonar.QualitygatesCreate{
						Name: myQualityGateName, // different from k8s resource name to test the fix
					}, nil, nil
				},
				SetDefaultFn: func(opt *sonar.QualitygatesSetDefaultOptions) (*http.Response, error) {
					// Verify the correct SonarQube quality gate name is used, not Kubernetes resource name
					if opt.Name != myQualityGateName {
						return nil, errors.New("expected SonarQube gate name but got: " + opt.Name)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: &v1alpha1.QualityGate{
				ObjectMeta: metav1.ObjectMeta{Name: "test-gate"}, // different from SonarQube name
				Spec: v1alpha1.QualityGateSpec{
					ForProvider: v1alpha1.QualityGateParameters{Name: "my-sonar-gate", Default: new(true)},
				},
			},
			want: want{o: managed.ExternalCreation{}},
		},
		"CreateWithDefaultTrueButSetDefaultFails": {
			client: &fake.MockQualityGatesClient{
				CreateFn: func(opt *sonar.QualitygatesCreateOptions) (*sonar.QualitygatesCreate, *http.Response, error) {
					return &sonar.QualitygatesCreate{Name: opt.Name}, nil, nil
				},
				SetDefaultFn: func(opt *sonar.QualitygatesSetDefaultOptions) (*http.Response, error) {
					return nil, errors.New("set default error")
				},
			},
			mg: newQualityGate(v1alpha1.QualityGateParameters{Name: "test-gate", Default: new(true)}),
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errors.New("set default error"), errDefaultQualityGate),
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityGatesClient: tc.client}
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
		client *fake.MockQualityGatesClient
		mg     *v1alpha1.QualityGate
		want   want
	}{
		"EmptyExternalNameReturnsError": {
			client: &fake.MockQualityGatesClient{},
			mg:     newQualityGate(v1alpha1.QualityGateParameters{}),
			want: want{
				o:   managed.ExternalUpdate{},
				err: fmt.Errorf("external name is not set for Quality Gate %s", "test-gate"),
			},
		},
		"SetAsDefaultWhenRequested": {
			client: &fake.MockQualityGatesClient{
				SetDefaultFn: func(opt *sonar.QualitygatesSetDefaultOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{Name: "test-gate", Default: new(true)})),
			want: want{o: managed.ExternalUpdate{}},
		},
		"SetAsDefaultFails": {
			client: &fake.MockQualityGatesClient{
				SetDefaultFn: func(opt *sonar.QualitygatesSetDefaultOptions) (*http.Response, error) {
					return nil, errors.New("set default error")
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{Name: "test-gate", Default: new(true)})),
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errors.New("set default error"), errDefaultQualityGate),
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityGatesClient: tc.client}
			got, err := e.Update(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Update", tc.want.err, err)
			controllertest.CheckDiff(t, "Update()", tc.want.o, got)
		})
	}
}

// TestUpdateAiCodeAssurance tests the AI Code Assurance reconciliation done
// by the Update method.
func TestUpdateAiCodeAssurance(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		desired  *bool
		observed bool
		builtIn  bool
		apiErr   error
		want     *sonar.QualitygatesSetAiCodeAssuranceOptions
		wantErr  error
	}{
		"UnsetIsUnmanaged": {observed: true},
		"AlreadyUpToDate":  {desired: new(true), observed: true},
		"Qualify": {
			desired: new(true),
			want:    &sonar.QualitygatesSetAiCodeAssuranceOptions{GateName: "external-gate", AiCodeAssurance: true},
		},
		"Disqualify": {
			desired:  new(false),
			observed: true,
			want:     &sonar.QualitygatesSetAiCodeAssuranceOptions{GateName: "external-gate", AiCodeAssurance: false},
		},
		"BuiltInIsRejected": {
			desired:  new(false),
			observed: true,
			builtIn:  true,
			wantErr:  errors.New(errSetAiCodeAssurance),
		},
		"APIFails": {
			desired: new(true),
			apiErr:  errors.New("unknown url"),
			want:    &sonar.QualitygatesSetAiCodeAssuranceOptions{GateName: "external-gate", AiCodeAssurance: true},
			wantErr: errors.Wrap(errors.New("unknown url"), errSetAiCodeAssurance),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got *sonar.QualitygatesSetAiCodeAssuranceOptions

			e := &external{qualityGatesClient: &fake.MockQualityGatesClient{
				SetAiCodeAssuranceFn: func(opt *sonar.QualitygatesSetAiCodeAssuranceOptions) (*http.Response, error) {
					got = opt

					if tc.apiErr != nil {
						return nil, tc.apiErr
					}

					return controllertest.Response(http.StatusOK), nil
				},
			}}

			qg := &v1alpha1.QualityGate{
				Spec: v1alpha1.QualityGateSpec{
					ForProvider: v1alpha1.QualityGateParameters{Name: "external-gate", AiCodeAssurance: tc.desired},
				},
				Status: v1alpha1.QualityGateStatus{
					AtProvider: v1alpha1.QualityGateObservation{IsAiCodeSupported: tc.observed, IsBuiltIn: tc.builtIn},
				},
			}
			meta.SetExternalName(qg, "external-gate")

			_, err := e.Update(context.Background(), qg)

			controllertest.CheckSameError(t, "Update", tc.wantErr, err)
			controllertest.CheckDiff(t, "SetAiCodeAssurance() options", tc.want, got)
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
		client *fake.MockQualityGatesClient
		mg     *v1alpha1.QualityGate
		want   want
	}{
		"EmptyExternalNameDoesNothing": {
			client: &fake.MockQualityGatesClient{},
			mg:     newQualityGate(v1alpha1.QualityGateParameters{}),
			want:   want{o: managed.ExternalDelete{}},
		},
		"SuccessfulDelete": {
			client: &fake.MockQualityGatesClient{
				DeleteFn: func(opt *sonar.QualitygatesDeleteOptions) (*http.Response, error) {
					// Verify the correct external name is used for deletion
					if opt.Name != myQualityGateName {
						return nil, errors.New("expected external name 'my-sonar-gate' but got: " + opt.Name)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: func() *v1alpha1.QualityGate {
				qg := &v1alpha1.QualityGate{
					ObjectMeta: metav1.ObjectMeta{
						Name:        "k8s-resource-name", // different from external name to test the fix
						Annotations: map[string]string{},
					},
				}
				meta.SetExternalName(qg, "my-sonar-gate") // this should be used for deletion

				return qg
			}(),
			want: want{o: managed.ExternalDelete{}},
		},
		"DeleteFails": {
			client: &fake.MockQualityGatesClient{
				DeleteFn: func(opt *sonar.QualitygatesDeleteOptions) (*http.Response, error) {
					return nil, errors.New("delete error")
				},
			},
			mg:   controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{})),
			want: want{o: managed.ExternalDelete{}, err: errors.Wrap(errors.New("delete error"), errDeleteQualityGate)},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityGatesClient: tc.client}
			got, err := e.Delete(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Delete", tc.want.err, err)
			controllertest.CheckDiff(t, "Delete()", tc.want.o, got)
		})
	}
}

// TestCreateSetsExternalNameToSonarQubeName tests external name is set
// to SonarQube name on create.
func TestCreateSetsExternalNameToSonarQubeName(t *testing.T) {
	t.Parallel()

	client := &fake.MockQualityGatesClient{
		CreateFn: func(opt *sonar.QualitygatesCreateOptions) (*sonar.QualitygatesCreate, *http.Response, error) {
			return &sonar.QualitygatesCreate{Name: "ActualSonarQubeName"}, nil, nil
		},
	}

	qg := &v1alpha1.QualityGate{
		ObjectMeta: metav1.ObjectMeta{Name: "k8s-resource-name"},
		Spec:       v1alpha1.QualityGateSpec{ForProvider: v1alpha1.QualityGateParameters{Name: "ActualSonarQubeName"}},
	}

	e := &external{qualityGatesClient: client}

	_, err := e.Create(context.Background(), qg)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Verify external name is set to the SonarQube name, not the ID
	externalName := meta.GetExternalName(qg)
	if externalName != "ActualSonarQubeName" {
		t.Errorf("Expected external name 'ActualSonarQubeName', got '%s'", externalName)
	}
}

// TestObserveLateInitializesConditionIds tests Observe late initializes
// condition IDs.
func TestObserveLateInitializesConditionIds(t *testing.T) {
	t.Parallel()

	client := &fake.MockQualityGatesClient{
		ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
			return &sonar.QualitygatesShow{
				Name:       "test-gate",
				CaycStatus: "compliant",
				IsBuiltIn:  false,
				IsDefault:  false,
				Conditions: []sonar.QualityGateCondition{
					{ID: myConditionID, Metric: "coverage", Error: "80", Op: "LT"},
					{ID: "cond-id-456", Metric: "bugs", Error: "0", Op: "GT"},
				},
				Actions: sonar.QualityGateActions{},
			}, nil, nil
		},
	}

	qg := newQualityGate(v1alpha1.QualityGateParameters{
		Name:    "test-gate",
		Default: new(false),
		Conditions: []v1alpha1.QualityGateConditionParameters{
			{Metric: "coverage", Error: "80", Op: new("LT")}, // no ID
			{Metric: "bugs", Error: "0", Op: new("GT")},      // no ID
		},
	})
	meta.SetExternalName(qg, "test-gate")

	e := &external{qualityGatesClient: client}

	obs, err := e.Observe(context.Background(), qg)
	if err != nil {
		t.Fatalf("Observe() error = %v", err)
	}

	// Verify ResourceLateInitialized is true because conditions got IDs
	if !obs.ResourceLateInitialized {
		t.Errorf("Expected ResourceLateInitialized = true, got false")
	}

	// Verify conditions now have IDs
	if len(qg.Spec.ForProvider.Conditions) != 2 {
		t.Fatalf("Expected 2 conditions, got %d", len(qg.Spec.ForProvider.Conditions))
	}

	if qg.Spec.ForProvider.Conditions[0].Id == nil {
		t.Errorf("Expected first condition to have ID, but it was nil")
	} else if *qg.Spec.ForProvider.Conditions[0].Id != myConditionID {
		t.Errorf("Expected first condition ID = 'cond-id-123', got '%s'", *qg.Spec.ForProvider.Conditions[0].Id)
	}

	if qg.Spec.ForProvider.Conditions[1].Id == nil {
		t.Errorf("Expected second condition to have ID, but it was nil")
	} else if *qg.Spec.ForProvider.Conditions[1].Id != "cond-id-456" {
		t.Errorf("Expected second condition ID = 'cond-id-456', got '%s'", *qg.Spec.ForProvider.Conditions[1].Id)
	}

	// Verify resource is up to date after late initialization
	if !obs.ResourceUpToDate {
		t.Errorf("Expected ResourceUpToDate = true after late initialization, got false")
	}
}

// TestObserveWithExistingConditionIds tests Observe with existing
// condition IDs.
func TestObserveWithExistingConditionIds(t *testing.T) {
	t.Parallel()

	client := &fake.MockQualityGatesClient{
		ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
			return &sonar.QualitygatesShow{
				Name:       "test-gate",
				CaycStatus: "compliant",
				IsBuiltIn:  false,
				IsDefault:  false,
				Conditions: []sonar.QualityGateCondition{
					{ID: myConditionID, Metric: "coverage", Error: "80", Op: "LT"},
				},
				Actions: sonar.QualityGateActions{},
			}, nil, nil
		},
	}

	qg := newQualityGate(v1alpha1.QualityGateParameters{
		Name:    "test-gate",
		Default: new(false),
		Conditions: []v1alpha1.QualityGateConditionParameters{
			{Id: new("cond-id-123"), Metric: "coverage", Error: "80", Op: new("LT")}, // already has ID
		},
	})
	meta.SetExternalName(qg, "test-gate")

	e := &external{qualityGatesClient: client}

	obs, err := e.Observe(context.Background(), qg)
	if err != nil {
		t.Fatalf("Observe() error = %v", err)
	}

	// Verify ResourceLateInitialized is false because nothing was late-initialized
	if obs.ResourceLateInitialized {
		t.Errorf("Expected ResourceLateInitialized = false, got true")
	}

	// Verify condition still has the same ID
	if qg.Spec.ForProvider.Conditions[0].Id == nil {
		t.Errorf("Expected condition to have ID, but it was nil")
	} else if *qg.Spec.ForProvider.Conditions[0].Id != myConditionID {
		t.Errorf("Expected condition ID = 'cond-id-123', got '%s'", *qg.Spec.ForProvider.Conditions[0].Id)
	}

	// Verify resource is up to date
	if !obs.ResourceUpToDate {
		t.Errorf("Expected ResourceUpToDate = true, got false")
	}
}

// TestObserveWithStaleConditionId tests Observe with stale condition ID.
func TestObserveWithStaleConditionId(t *testing.T) {
	t.Parallel()

	client := &fake.MockQualityGatesClient{
		ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
			return &sonar.QualitygatesShow{
				Name:       "test-gate",
				CaycStatus: "compliant",
				IsBuiltIn:  false,
				IsDefault:  false,
				Conditions: []sonar.QualityGateCondition{
					{ID: "new-id-789", Metric: "coverage", Error: "80", Op: "LT"}, // new ID
				},
				Actions: sonar.QualityGateActions{},
			}, nil, nil
		},
	}

	qg := newQualityGate(v1alpha1.QualityGateParameters{
		Name:    "test-gate",
		Default: new(false),
		Conditions: []v1alpha1.QualityGateConditionParameters{
			{Id: new("old-stale-id"), Metric: "coverage", Error: "80", Op: new("LT")}, // stale ID
		},
	})
	meta.SetExternalName(qg, "test-gate")

	e := &external{qualityGatesClient: client}

	obs, err := e.Observe(context.Background(), qg)
	if err != nil {
		t.Fatalf("Observe() error = %v", err)
	}

	// Verify ResourceLateInitialized is true because the stale ID was updated
	if !obs.ResourceLateInitialized {
		t.Errorf("Expected ResourceLateInitialized = true, got false")
	}

	// Verify condition ID was updated to the new ID
	if qg.Spec.ForProvider.Conditions[0].Id == nil {
		t.Errorf("Expected condition to have ID, but it was nil")
	} else if *qg.Spec.ForProvider.Conditions[0].Id != "new-id-789" {
		t.Errorf("Expected condition ID to be updated to 'new-id-789', got '%s'", *qg.Spec.ForProvider.Conditions[0].Id)
	}

	// Verify resource is up to date after fixing the stale ID
	if !obs.ResourceUpToDate {
		t.Errorf("Expected ResourceUpToDate = true after stale ID update, got false")
	}
}

// TestUpdateWithConditions tests Update with conditions.
func TestUpdateWithConditions(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalUpdate
		err error
	}

	cases := map[string]struct {
		client *fake.MockQualityGatesClient
		mg     *v1alpha1.QualityGate
		want   want
	}{
		"UpdateWithNewCondition": {
			client: &fake.MockQualityGatesClient{
				CreateConditionFn: func(opt *sonar.QualitygatesCreateConditionOptions) (*sonar.QualitygatesCreateCondition, *http.Response, error) {
					return &sonar.QualitygatesCreateCondition{
						ID:     "new-id-123",
						Metric: opt.Metric,
						Error:  opt.Error,
						Op:     opt.Op,
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:       "test-gate",
				Conditions: []v1alpha1.QualityGateConditionParameters{{Metric: "coverage", Error: "80", Op: new("LT")}},
			})),
			want: want{o: managed.ExternalUpdate{}},
		},
		"UpdateDeletesOrphanedCondition": {
			client: &fake.MockQualityGatesClient{
				DeleteConditionFn: func(opt *sonar.QualitygatesDeleteConditionOptions) (*http.Response, error) {
					if opt.ID != "orphan-id" {
						return nil, errors.New("expected to delete orphan-id")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", &v1alpha1.QualityGate{
				ObjectMeta: metav1.ObjectMeta{Name: "test-gate", Annotations: map[string]string{}},
				Spec: v1alpha1.QualityGateSpec{
					ForProvider: v1alpha1.QualityGateParameters{
						Name:       "test-gate",
						Conditions: []v1alpha1.QualityGateConditionParameters{},
					},
				},
				Status: v1alpha1.QualityGateStatus{
					AtProvider: v1alpha1.QualityGateObservation{
						Conditions: []v1alpha1.QualityGateConditionObservation{
							{ID: "orphan-id", Metric: "coverage", Error: "80"},
						},
					},
				},
			}),
			want: want{o: managed.ExternalUpdate{}},
		},
		"UpdateConditionError": {
			client: &fake.MockQualityGatesClient{
				UpdateConditionFn: func(opt *sonar.QualitygatesUpdateConditionOptions) (*http.Response, error) {
					return nil, errors.New("update error")
				},
			},
			mg: controllertest.WithExternalName("test-gate", &v1alpha1.QualityGate{
				ObjectMeta: metav1.ObjectMeta{Name: "test-gate", Annotations: map[string]string{}},
				Spec: v1alpha1.QualityGateSpec{
					ForProvider: v1alpha1.QualityGateParameters{
						Name: "test-gate",
						Conditions: []v1alpha1.QualityGateConditionParameters{
							{Id: new("existing-id"), Metric: "coverage", Error: "90", Op: new("LT")},
						},
					},
				},
				Status: v1alpha1.QualityGateStatus{
					AtProvider: v1alpha1.QualityGateObservation{
						Conditions: []v1alpha1.QualityGateConditionObservation{
							{ID: "existing-id", Metric: "coverage", Error: "80", Op: "LT"},
						},
					},
				},
			}),
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errors.Wrapf(errors.New("update error"), "cannot update SonarQube Quality Gate Condition with ID %s", "existing-id"), "cannot sync Quality Gate Conditions"),
			},
		},
		"CreateConditionError": {
			client: &fake.MockQualityGatesClient{
				CreateConditionFn: func(opt *sonar.QualitygatesCreateConditionOptions) (*sonar.QualitygatesCreateCondition, *http.Response, error) {
					return nil, nil, errors.New("create error")
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:       "test-gate",
				Conditions: []v1alpha1.QualityGateConditionParameters{{Metric: "coverage", Error: "80"}},
			})),
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errors.Wrapf(errors.New("create error"), "cannot create SonarQube Quality Gate Condition for Quality Gate %s", "test-gate"), "cannot sync Quality Gate Conditions"),
			},
		},
		"DeleteConditionError": {
			client: &fake.MockQualityGatesClient{
				DeleteConditionFn: func(opt *sonar.QualitygatesDeleteConditionOptions) (*http.Response, error) {
					return nil, errors.New("delete error")
				},
			},
			mg: controllertest.WithExternalName("test-gate", &v1alpha1.QualityGate{
				ObjectMeta: metav1.ObjectMeta{Name: "test-gate", Annotations: map[string]string{}},
				Spec: v1alpha1.QualityGateSpec{
					ForProvider: v1alpha1.QualityGateParameters{
						Name:       "test-gate",
						Conditions: []v1alpha1.QualityGateConditionParameters{},
					},
				},
				Status: v1alpha1.QualityGateStatus{
					AtProvider: v1alpha1.QualityGateObservation{
						Conditions: []v1alpha1.QualityGateConditionObservation{
							{ID: "orphan-id", Metric: "coverage", Error: "80"},
						},
					},
				},
			}),
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.Wrap(errors.Wrapf(errors.New("delete error"), "cannot delete SonarQube Quality Gate Condition with ID %s", "orphan-id"), "cannot sync Quality Gate Conditions"),
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityGatesClient: tc.client}
			got, err := e.Update(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Update", tc.want.err, err)
			controllertest.CheckDiff(t, "Update()", tc.want.o, got)
			// Note: Late-initialization happens in Observe, not Update
		})
	}
}

// TestObserveWithConditions tests Observe with conditions.
func TestObserveWithConditions(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalObservation
		err error
	}

	cases := map[string]struct {
		client *fake.MockQualityGatesClient
		mg     *v1alpha1.QualityGate
		want   want
	}{
		"ConditionsUpToDate": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "test-gate",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  false,
						Conditions: []sonar.QualityGateCondition{{ID: "1", Metric: "coverage", Error: "80", Op: "LT"}},
						Actions:    sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:    "test-gate",
				Default: new(false),
				Conditions: []v1alpha1.QualityGateConditionParameters{
					{Id: new("1"), Metric: "coverage", Error: "80", Op: new("LT")},
				},
			})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        true,
					ResourceLateInitialized: false,
				},
			},
		},
		"ConditionsNotUpToDate": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "test-gate",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  false,
						Conditions: []sonar.QualityGateCondition{{ID: "1", Metric: "coverage", Error: "80", Op: "LT"}},
						Actions:    sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:    "test-gate",
				Default: new(false),
				Conditions: []v1alpha1.QualityGateConditionParameters{
					{Id: new("1"), Metric: "coverage", Error: "90", Op: new("LT")},
				},
			})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        false,
					ResourceLateInitialized: false,
				},
			},
		},
		"OrphanedConditionNotUpToDate": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "test-gate",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  false,
						Conditions: []sonar.QualityGateCondition{
							{ID: "orphan", Metric: "coverage", Error: "80", Op: "LT"},
						},
						Actions: sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:       "test-gate",
				Default:    new(false),
				Conditions: []v1alpha1.QualityGateConditionParameters{},
			})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        false,
					ResourceLateInitialized: false,
				},
			},
		},
		"NewConditionNotUpToDate": {
			client: &fake.MockQualityGatesClient{
				ShowFn: func(opt *sonar.QualitygatesShowOptions) (*sonar.QualitygatesShow, *http.Response, error) {
					return &sonar.QualitygatesShow{
						Name:       "test-gate",
						CaycStatus: "compliant",
						IsBuiltIn:  false,
						IsDefault:  false,
						Conditions: []sonar.QualityGateCondition{},
						Actions:    sonar.QualityGateActions{},
					}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("test-gate", newQualityGate(v1alpha1.QualityGateParameters{
				Name:       "test-gate",
				Default:    new(false),
				Conditions: []v1alpha1.QualityGateConditionParameters{{Metric: "coverage", Error: "80"}},
			})),
			want: want{
				o: managed.ExternalObservation{
					ResourceExists:          true,
					ResourceUpToDate:        false,
					ResourceLateInitialized: false,
				},
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityGatesClient: tc.client}
			got, err := e.Observe(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Observe", tc.want.err, err)
			controllertest.CheckDiff(t, "Observe()", tc.want.o, got)
		})
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
