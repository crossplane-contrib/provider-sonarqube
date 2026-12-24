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

package qualityprofile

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
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache/cachetest"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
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

// newQualityProfile returns a QualityProfile with the given parameters.
func newQualityProfile(params v1alpha1.QualityProfileParameters) *v1alpha1.QualityProfile {
	return &v1alpha1.QualityProfile{
		ObjectMeta: metav1.ObjectMeta{Name: "test-profile"},
		Spec:       v1alpha1.QualityProfileSpec{ForProvider: params},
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
		qualityProfilesClient *fake.MockQualityProfilesClient
		rulesClient           *fake.MockRulesClient
		mg                    *v1alpha1.QualityProfile
		want                  want
	}{
		"EmptyExternalNameReturnsNotExists": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{},
			rulesClient:           &fake.MockRulesClient{},
			mg:                    newQualityProfile(v1alpha1.QualityProfileParameters{}),
			want:                  want{o: managed.ExternalObservation{ResourceExists: false}},
		},
		"ShowFailsReturnsError": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ShowFn: func(opt *sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
					return nil, nil, errors.New("api error")
				},
			},
			rulesClient: &fake.MockRulesClient{},
			mg:          controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{})),
			want: want{
				o:   managed.ExternalObservation{},
				err: errors.Wrap(errors.New("api error"), errShowQualityProfile),
			},
		},
		"ShowNotFoundReturnsNotExists": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ShowFn: func(opt *sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
					return nil, &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, errors.New("not found")
				},
			},
			rulesClient: &fake.MockRulesClient{},
			mg:          controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{})),
			want:        want{o: managed.ExternalObservation{ResourceExists: false}},
		},
		"SuccessfulObserveResourceExists": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ShowFn: func(opt *sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
					return &sonar.QualityprofilesShow{
						Profile: sonar.QualityprofilesShownProfile{
							Key:             "AU-TpxcA-iU5OvuD2FLz",
							Name:            "test-profile",
							Language:        "java",
							LanguageName:    "Java",
							IsBuiltIn:       false,
							IsDefault:       false,
							IsInherited:     false,
							ActiveRuleCount: 0,
						},
					}, nil, nil
				},
			},
			rulesClient: &fake.MockRulesClient{
				SearchFn: func(opt *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
					return &sonar.RulesSearch{Rules: []sonar.RulesDetails{}, Paging: sonar.Paging{Total: 0}}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{
				Name:     "test-profile",
				Language: "java",
				Default:  new(false),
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
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ShowFn: func(opt *sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
					return &sonar.QualityprofilesShow{
						Profile: sonar.QualityprofilesShownProfile{
							Key:          "AU-TpxcA-iU5OvuD2FLz",
							Name:         "different-name",
							Language:     "java",
							LanguageName: "Java",
							IsBuiltIn:    false,
							IsDefault:    false,
						},
					}, nil, nil
				},
			},
			rulesClient: &fake.MockRulesClient{
				SearchFn: func(opt *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
					return &sonar.RulesSearch{Rules: []sonar.RulesDetails{}, Paging: sonar.Paging{Total: 0}}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{
				Name:     "test-profile",
				Language: "java",
				Default:  new(false),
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
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ShowFn: func(opt *sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
					return &sonar.QualityprofilesShow{
						Profile: sonar.QualityprofilesShownProfile{
							Key:          "AU-TpxcA-iU5OvuD2FLz",
							Name:         "test-profile",
							Language:     "java",
							LanguageName: "Java",
							IsBuiltIn:    false,
							IsDefault:    true,
						},
					}, nil, nil
				},
			},
			rulesClient: &fake.MockRulesClient{
				SearchFn: func(opt *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
					return &sonar.RulesSearch{Rules: []sonar.RulesDetails{}, Paging: sonar.Paging{Total: 0}}, nil, nil
				},
			},
			mg: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{
				Name:     "test-profile",
				Language: "java",
				Default:  nil,
			})),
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

			e := &external{qualityProfilesClient: tc.qualityProfilesClient, rulesClient: tc.rulesClient}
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
		qualityProfilesClient *fake.MockQualityProfilesClient
		mg                    *v1alpha1.QualityProfile
		want                  want
	}{
		"SuccessfulCreate": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				CreateFn: func(opt *sonar.QualityprofilesCreateOptions) (*sonar.QualityprofilesCreate, *http.Response, error) {
					return &sonar.QualityprofilesCreate{
						Profile: sonar.QualityprofilesCreatedProfile{
							Key:          "AU-TpxcA-iU5OvuD2FLz",
							Name:         opt.Name,
							Language:     opt.Language,
							LanguageName: "Java",
							IsInherited:  false,
							IsDefault:    false,
						},
					}, nil, nil
				},
			},
			mg:   newQualityProfile(v1alpha1.QualityProfileParameters{Name: "test-profile", Language: "java"}),
			want: want{o: managed.ExternalCreation{}},
		},
		"CreateFails": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				CreateFn: func(opt *sonar.QualityprofilesCreateOptions) (*sonar.QualityprofilesCreate, *http.Response, error) {
					return nil, nil, errors.New("api error")
				},
			},
			mg: newQualityProfile(v1alpha1.QualityProfileParameters{Name: "test-profile", Language: "java"}),
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.Wrap(errors.New("api error"), errCreateQualityProfile),
			},
		},
		"CreateWithDefault": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				CreateFn: func(opt *sonar.QualityprofilesCreateOptions) (*sonar.QualityprofilesCreate, *http.Response, error) {
					return &sonar.QualityprofilesCreate{
						Profile: sonar.QualityprofilesCreatedProfile{
							Key:      "AU-TpxcA-iU5OvuD2FLz",
							Name:     opt.Name,
							Language: opt.Language,
						},
					}, controllertest.Response(http.StatusOK), nil
				},
				SetDefaultFn: func(opt *sonar.QualityprofilesSetDefaultOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newQualityProfile(v1alpha1.QualityProfileParameters{
				Name:     "test-profile",
				Language: "java",
				Default:  new(true),
			}),
			want: want{o: managed.ExternalCreation{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityProfilesClient: tc.qualityProfilesClient}
			got, err := e.Create(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Create", tc.want.err, err)
			controllertest.CheckDiff(t, "Create()", tc.want.o, got)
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
		qualityProfilesClient *fake.MockQualityProfilesClient
		mg                    *v1alpha1.QualityProfile
		want                  want
	}{
		"SuccessfulDelete": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				DeleteFn: func(opt *sonar.QualityprofilesDeleteOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{Name: "test-profile", Language: "java"})),
			want: want{o: managed.ExternalDelete{}},
		},
		"DeleteFails": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				DeleteFn: func(opt *sonar.QualityprofilesDeleteOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			mg:   controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", newQualityProfile(v1alpha1.QualityProfileParameters{Name: "test-profile", Language: "java"})),
			want: want{o: managed.ExternalDelete{}, err: errors.Wrap(errors.New("api error"), errDeleteQualityProfile)},
		},
		"EmptyExternalNameReturnsNil": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{},
			mg:                    newQualityProfile(v1alpha1.QualityProfileParameters{Name: "test-profile", Language: "java"}),
			want:                  want{o: managed.ExternalDelete{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityProfilesClient: tc.qualityProfilesClient}
			got, err := e.Delete(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Delete", tc.want.err, err)
			controllertest.CheckDiff(t, "Delete()", tc.want.o, got)
		})
	}
}

// TestSyncQualityProfileRules tests syncQualityProfileRules.
func TestSyncQualityProfileRules(t *testing.T) {
	t.Parallel()

	type args struct {
		cr           *v1alpha1.QualityProfile
		associations map[string]instance.QualityProfileRuleAssociation
	}

	type want struct {
		err error
	}

	cases := map[string]struct {
		qualityProfilesClient *fake.MockQualityProfilesClient
		args                  args
		want                  want
	}{
		"EmptyAssociations": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{},
			args: args{
				cr:           controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", &v1alpha1.QualityProfile{}),
				associations: map[string]instance.QualityProfileRuleAssociation{},
			},
			want: want{},
		},
		"ActivateNewRules": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ActivateRuleFn: func(opt *sonar.QualityprofilesActivateRuleOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				cr: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", &v1alpha1.QualityProfile{}),
				associations: map[string]instance.QualityProfileRuleAssociation{
					"java:S1144": {
						Spec:        &v1alpha1.QualityProfileRuleParameters{Rule: new("java:S1144")},
						Observation: nil,
						UpToDate:    false,
					},
				},
			},
			want: want{},
		},
		"DeactivateUnwantedRules": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				DeactivateRuleFn: func(opt *sonar.QualityprofilesDeactivateRuleOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				cr: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", &v1alpha1.QualityProfile{}),
				associations: map[string]instance.QualityProfileRuleAssociation{
					"java:S1144": {
						Spec:        nil,
						Observation: &v1alpha1.QualityProfileRuleObservation{Key: "java:S1144"},
						UpToDate:    false,
					},
				},
			},
			want: want{},
		},
		"UpdateOutdatedRules": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				ActivateRuleFn: func(opt *sonar.QualityprofilesActivateRuleOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{
				cr: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", &v1alpha1.QualityProfile{}),
				associations: map[string]instance.QualityProfileRuleAssociation{
					"java:S1144": {
						Spec:        &v1alpha1.QualityProfileRuleParameters{Rule: new("java:S1144"), Severity: new("CRITICAL")},
						Observation: &v1alpha1.QualityProfileRuleObservation{Key: "java:S1144", Severity: "MAJOR"},
						UpToDate:    false,
					},
				},
			},
			want: want{},
		},
		"ErrorAggregation": {
			qualityProfilesClient: &fake.MockQualityProfilesClient{
				DeactivateRuleFn: func(opt *sonar.QualityprofilesDeactivateRuleOptions) (*http.Response, error) {
					return nil, errors.New("deactivate error")
				},
				ActivateRuleFn: func(opt *sonar.QualityprofilesActivateRuleOptions) (*http.Response, error) {
					return nil, errors.New("activate error")
				},
			},
			args: args{
				cr: controllertest.WithExternalName("AU-TpxcA-iU5OvuD2FLz", &v1alpha1.QualityProfile{}),
				associations: map[string]instance.QualityProfileRuleAssociation{
					"java:S1144": {
						Spec:        nil,
						Observation: &v1alpha1.QualityProfileRuleObservation{Key: "java:S1144"},
						UpToDate:    false,
					},
					"java:S1145": {
						Spec:        &v1alpha1.QualityProfileRuleParameters{Rule: new("java:S1145")},
						Observation: nil,
						UpToDate:    false,
					},
				},
			},
			want: want{
				// Error should be returned but should contain aggregated errors
				// We just check it's not nil below
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{qualityProfilesClient: tc.qualityProfilesClient}
			err := e.syncQualityProfileRules(context.Background(), tc.args.cr, tc.args.associations)

			// Special case for error aggregation test
			if name == "ErrorAggregation" {
				if err == nil {
					t.Error("syncQualityProfileRules() expected error for ErrorAggregation case, got nil")
				}

				return
			}

			controllertest.CheckSameError(t, "syncQualityProfileRules", tc.want.err, err)
		})
	}
}

// TestObserveParent tests that Observe reports the parent of a Quality
// Profile and detects its drift.
func TestObserveParent(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		reason         string
		isInherited    bool
		inheritanceErr error
		parent         *string
		wantParent     string
		wantUpToDate   bool
		wantErr        error
	}{
		"UnmanagedParentIsUpToDate": {
			reason:       "An unset parent is not managed",
			isInherited:  true,
			wantParent:   "Sonar way",
			wantUpToDate: true,
		},
		"MatchingParentIsUpToDate": {
			reason:       "The desired parent is observed",
			isInherited:  true,
			parent:       new("Sonar way"),
			wantParent:   "Sonar way",
			wantUpToDate: true,
		},
		"MissingParentIsOutOfDate": {reason: "A desired parent is not set yet", parent: new("Sonar way")},
		"UnwantedParentIsOutOfDate": {
			reason:      "An empty parent requires the inheritance to be removed",
			isInherited: true,
			parent:      new(""),
			wantParent:  "Sonar way",
		},
		"NoParentIsUpToDate": {
			reason:       "An empty parent matches a profile without parent",
			parent:       new(""),
			wantUpToDate: true,
		},
		"InheritanceError": {
			reason:         "A failure to read the inheritance is returned",
			isInherited:    true,
			inheritanceErr: errors.New("boom"),
			wantErr:        errors.Wrap(errors.New("boom"), errInheritanceQualityProfile),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := external{
				qualityProfilesClient: &fake.MockQualityProfilesClient{
					ShowFn: func(_ *sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
						return &sonar.QualityprofilesShow{Profile: sonar.QualityprofilesShownProfile{
							Key: "key", Name: "child", Language: "go", IsInherited: tc.isInherited,
						}}, controllertest.Response(http.StatusOK), nil
					},
					// Left unset for profiles without parent: calling it fails.
					InheritanceFn: func(opt *sonar.QualityprofilesInheritanceOptions) (*sonar.QualityprofilesInheritance, *http.Response, error) {
						if !tc.isInherited || opt.QualityProfile != "child" || opt.Language != "go" {
							return nil, nil, errors.Errorf("unexpected inheritance call: %+v", opt)
						}

						if tc.inheritanceErr != nil {
							return nil, nil, tc.inheritanceErr
						}

						return &sonar.QualityprofilesInheritance{
							Ancestors: []sonar.QualityprofilesInheritanceProfile{{Key: "parent", Name: "Sonar way"}},
						}, controllertest.Response(http.StatusOK), nil
					},
				},
				rulesClient: &fake.MockRulesClient{
					SearchFn: func(_ *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
						return &sonar.RulesSearch{
							Rules:   []sonar.RulesDetails{{Key: "go:S100"}},
							Actives: map[string][]sonar.RulesActivation{"go:S100": {{QProfile: "key", Inherit: "INHERITED"}}},
							Paging:  sonar.Paging{Total: 1},
						}, controllertest.Response(http.StatusOK), nil
					},
				},
			}

			profile := &v1alpha1.QualityProfile{
				ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{meta.AnnotationKeyExternalName: "key"}},
				Spec: v1alpha1.QualityProfileSpec{ForProvider: v1alpha1.QualityProfileParameters{
					Name: "child", Language: "go", Parent: tc.parent,
				}},
			}

			got, err := e.Observe(context.Background(), profile)
			if diff := cmp.Diff(tc.wantErr, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Fatalf("\n%s\ne.Observe(...): -want error, +got error:\n%s", tc.reason, diff)
			}

			if got.ResourceUpToDate != tc.wantUpToDate {
				t.Errorf("\n%s\ne.Observe(...): ResourceUpToDate = %t, want %t", tc.reason, got.ResourceUpToDate, tc.wantUpToDate)
			}

			if profile.Status.AtProvider.Parent != tc.wantParent {
				t.Errorf("\n%s\ne.Observe(...): parent = %q, want %q", tc.reason, profile.Status.AtProvider.Parent, tc.wantParent)
			}

			if diff := cmp.Diff(tc.parent, profile.Spec.ForProvider.Parent); diff != "" {
				t.Errorf("\n%s\ne.Observe(...): parent must not be late initialized: -want, +got:\n%s", tc.reason, diff)
			}
		})
	}
}

// TestUpdateParent tests that Update changes the parent before synchronizing
// the rules against the resulting profile.
func TestUpdateParent(t *testing.T) {
	t.Parallel()

	errBoom := errors.New("boom")

	cases := map[string]struct {
		reason    string
		parent    *string
		changeErr error
		searchErr error
		wantCalls []string
		wantErr   error
	}{
		"UnmanagedParent": {
			reason:    "The parent is left alone, and stale rules are synchronized",
			wantCalls: []string{"reset go:S2", "activate go:S3"},
		},
		"UpToDateParent": {
			reason:    "The parent is not changed when it already matches",
			parent:    new("old"),
			wantCalls: []string{"reset go:S2", "activate go:S3"},
		},
		"SetParent": {
			reason:    "Rules inherited from the new parent are neither activated nor deactivated",
			parent:    new("new"),
			wantCalls: []string{"parent new"},
		},
		"RemoveParent": {
			reason:    "An empty parent removes the inheritance",
			parent:    new(""),
			wantCalls: []string{"parent "},
		},
		"ChangeParentError": {
			reason:    "A failure to change the parent stops the update",
			parent:    new("new"),
			changeErr: errBoom,
			wantCalls: []string{"parent new"},
			wantErr:   errors.Wrap(errBoom, errParentQualityProfile),
		},
		"RefreshRulesError": {
			reason:    "A failure to read the rules after the change is returned",
			parent:    new("new"),
			searchErr: errBoom,
			wantCalls: []string{"parent new"},
			wantErr:   errors.Wrap(errBoom, errShowQualityProfile),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var calls []string

			e := external{
				qualityProfilesClient: &fake.MockQualityProfilesClient{
					ChangeParentFn: func(opt *sonar.QualityprofilesChangeParentOptions) (*http.Response, error) {
						calls = append(calls, "parent "+opt.ParentQualityProfile)

						if tc.changeErr != nil {
							return nil, tc.changeErr
						}

						return controllertest.Response(http.StatusOK), nil
					},
					ActivateRuleFn: func(opt *sonar.QualityprofilesActivateRuleOptions) (*http.Response, error) {
						verb := "activate "
						if opt.Reset {
							verb = "reset "
						}

						calls = append(calls, verb+opt.Rule)

						return controllertest.Response(http.StatusOK), nil
					},
				},
				rulesClient: &fake.MockRulesClient{
					SearchFn: func(_ *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
						return &sonar.RulesSearch{
							Rules:   []sonar.RulesDetails{{Key: "go:S3"}},
							Actives: map[string][]sonar.RulesActivation{"go:S3": {{QProfile: "key", Inherit: "INHERITED"}}},
							Paging:  sonar.Paging{Total: 1},
						}, controllertest.Response(http.StatusOK), tc.searchErr
					},
				},
			}

			profile := &v1alpha1.QualityProfile{
				ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{meta.AnnotationKeyExternalName: "key"}},
				Spec: v1alpha1.QualityProfileSpec{ForProvider: v1alpha1.QualityProfileParameters{
					Name: "child", Language: "go", Parent: tc.parent,
					Rules: []v1alpha1.QualityProfileRuleParameters{{Rule: new("go:S3")}},
				}},
				Status: v1alpha1.QualityProfileStatus{AtProvider: v1alpha1.QualityProfileObservation{
					Name: "child", Parent: "old",
					Rules: []v1alpha1.QualityProfileRuleObservation{
						{Key: "go:S1", Inheritance: "INHERITED"},
						{Key: "go:S2", Inheritance: "OVERRIDES"},
					},
				}},
			}

			_, err := e.Update(context.Background(), profile)
			if diff := cmp.Diff(tc.wantErr, err, controllertest.EquateErrorMessages()); diff != "" {
				t.Errorf("\n%s\ne.Update(...): -want error, +got error:\n%s", tc.reason, diff)
			}

			if diff := cmp.Diff(tc.wantCalls, calls); diff != "" {
				t.Errorf("\n%s\ne.Update(...): -want calls, +got calls:\n%s", tc.reason, diff)
			}
		})
	}
}

// TestResetUnlistedQualityProfileRuleOverridesError tests that a failed reset
// is reported.
func TestResetUnlistedQualityProfileRuleOverridesError(t *testing.T) {
	t.Parallel()

	e := external{qualityProfilesClient: &fake.MockQualityProfilesClient{}}
	associations := instance.GenerateQualityProfileRulesAssociation(nil, []v1alpha1.QualityProfileRuleObservation{{Key: "go:S1", Inheritance: "OVERRIDES"}})

	errs := e.resetUnlistedQualityProfileRuleOverrides(context.Background(), "key", associations)
	if len(errs) != 1 {
		t.Errorf("resetUnlistedQualityProfileRuleOverrides(...): got %d errors, want 1", len(errs))
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}

// TestObserveCachesRules tests that the rules of an unchanged profile are
// fetched once, and that every observation gets its own copy of them.
func TestObserveCachesRules(t *testing.T) {
	t.Parallel()

	const key = "profile"

	searches := 0
	client := &external{
		cache: cachetest.NewScoped(t),
		qualityProfilesClient: &fake.MockQualityProfilesClient{
			ShowFn: func(*sonar.QualityprofilesShowOptions) (*sonar.QualityprofilesShow, *http.Response, error) {
				resp := controllertest.Response(http.StatusOK)
				resp.Header = http.Header{"Date": {"Thu, 01 Jan 2026 13:00:00 GMT"}}

				return &sonar.QualityprofilesShow{Profile: sonar.QualityprofilesShownProfile{Key: key, RulesUpdatedAt: "2026-01-01T12:00:00+0000", ActiveRuleCount: 1}}, resp, nil
			},
		},
		rulesClient: &fake.MockRulesClient{
			SearchFn: func(*sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
				searches++

				return &sonar.RulesSearch{
					Rules:   []sonar.RulesDetails{{Key: "java:S1000"}},
					Actives: map[string][]sonar.RulesActivation{"java:S1000": {{QProfile: key, Params: []sonar.RulesParamKV{{Key: "max", Value: "5"}}}}},
					Paging:  sonar.Paging{Total: 1},
				}, controllertest.Response(http.StatusOK), nil
			},
		},
	}

	for range 2 {
		profile := &v1alpha1.QualityProfile{}
		meta.SetExternalName(profile, key)

		_, err := client.Observe(context.Background(), profile)
		if err != nil {
			t.Fatalf("Observe() error = %v", err)
		}

		rules := profile.Status.AtProvider.Rules
		if len(rules) != 1 || rules[0].Parameters["max"] != "5" {
			t.Fatalf("Observe() rules = %v, want java:S1000 with max=5", rules)
		}

		rules[0].Parameters["max"] = "changed"
	}

	if searches != 1 {
		t.Errorf("Observe() searched the rules %d times, want 1", searches)
	}
}

// TestNewExternalBindsCache tests that the cache is confined to the connection
// of the external client.
func TestNewExternalBindsCache(t *testing.T) {
	t.Parallel()

	config := common.Config{BaseURL: "http://localhost:9000", AuthType: common.PersonalAccessToken, Token: "token"}

	ext, ok := newController().NewExternal(nil, config).(*external)
	if !ok {
		t.Fatal("NewExternal() did not return an *external")
	}

	if ext.cache.Store == nil || ext.cache.Scope != cache.ScopeFromConfig(config) {
		t.Errorf("NewExternal() cache = %v, want the default store bound to the connection", ext.cache)
	}
}
