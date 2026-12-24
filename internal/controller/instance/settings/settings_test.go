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

package settings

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
	// settingsTestProjectKey is a test project key.
	settingsTestProjectKey = "my-project-key"
	// settingsSonarBaseURLKey is a SonarQube base URL setting key.
	settingsSonarBaseURLKey = "sonar.core.serverBaseURL"
	// settingsSonarExclusionsKey is a SonarQube exclusions setting key.
	settingsSonarExclusionsKey = "sonar.exclusions"
)

// Unlike many Kubernetes projects Crossplane does not use third party testing
// libraries, per the common Go test review comments. Crossplane encourages the
// use of table driven unit tests. The tests of the crossplane-runtime project
// are representative of the testing style Crossplane encourages.
//
// https://github.com/golang/go/wiki/TestComments
// https://github.com/crossplane/crossplane/blob/master/CONTRIBUTING.md#contributing-code

// newSettings returns a Settings with the given parameters.
func newSettings(params v1alpha1.SettingsParameters) *v1alpha1.Settings {
	return &v1alpha1.Settings{
		ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
		Spec:       v1alpha1.SettingsSpec{ForProvider: params},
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
		client *fake.MockSettingsClient
		mg     *v1alpha1.Settings
		want   want
	}{
		"DeletingReturnsNotExists": {
			client: &fake.MockSettingsClient{},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings", DeletionTimestamp: &metav1.Time{Time: time.Now()}},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsTestProjectKey: {Value: new("https://sonarqube.example.com")},
						},
					},
				},
			},
			want: want{o: managed.ExternalObservation{ResourceExists: false}},
		},
		"ValuesCallFails": {
			client: &fake.MockSettingsClient{
				ValuesFn: func(opt *sonar.SettingsValuesOptions) (*sonar.SettingsValues, *http.Response, error) {
					return nil, nil, errors.New("api error")
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{
				o:   managed.ExternalObservation{},
				err: errors.Wrap(errors.New("api error"), "failed to get settings values"),
			},
		},
		"SuccessfulObserveResourceExists": {
			client: &fake.MockSettingsClient{
				ValuesFn: func(opt *sonar.SettingsValuesOptions) (*sonar.SettingsValues, *http.Response, error) {
					return &sonar.SettingsValues{
						Settings: []sonar.SettingValue{
							{Key: settingsSonarBaseURLKey, Value: "https://sonarqube.example.com"},
						},
					}, nil, nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}},
		},
		"ResourceNotUpToDateWhenValuesDiffer": {
			client: &fake.MockSettingsClient{
				ValuesFn: func(opt *sonar.SettingsValuesOptions) (*sonar.SettingsValues, *http.Response, error) {
					return &sonar.SettingsValues{
						Settings: []sonar.SettingValue{{Value: "https://different-url.com"}},
					}, nil, nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false}},
		},
		"ResourceNotUpToDateWhenSettingMissing": {
			client: &fake.MockSettingsClient{
				ValuesFn: func(opt *sonar.SettingsValuesOptions) (*sonar.SettingsValues, *http.Response, error) {
					return &sonar.SettingsValues{Settings: []sonar.SettingValue{}}, nil, nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false}},
		},
		"MultipleSettingsAllUpToDate": {
			client: &fake.MockSettingsClient{
				ValuesFn: func(opt *sonar.SettingsValuesOptions) (*sonar.SettingsValues, *http.Response, error) {
					return &sonar.SettingsValues{
						Settings: []sonar.SettingValue{
							{Key: settingsSonarBaseURLKey, Value: "https://sonarqube.example.com"},
							{Key: settingsSonarExclusionsKey, Values: []string{"**/*.test.js", "**/*.spec.js"}},
							{
								Key: "sonar.issue.enforce.multicriteria",
								FieldValues: []map[string]string{
									{"1.ruleKey": "squid:S1134", "1.resourceKey": "**/*.java"},
								},
							},
						},
					}, nil, nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey:    {Value: new("https://sonarqube.example.com")},
					settingsSonarExclusionsKey: {Values: new([]string{"**/*.test.js", "**/*.spec.js"})},
					"sonar.issue.enforce.multicriteria": {
						FieldValues: new(map[string]string{
							"1.ruleKey":     "squid:S1134",
							"1.resourceKey": "**/*.java",
						}),
					},
				},
			}),
			want: want{o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}},
		},
		"ObserveWithComponent": {
			client: &fake.MockSettingsClient{
				ValuesFn: func(opt *sonar.SettingsValuesOptions) (*sonar.SettingsValues, *http.Response, error) {
					// Verify component is passed correctly
					if opt.Component != settingsTestProjectKey {
						return nil, nil, errors.New("expected component to be 'settingsTestProjectKey'")
					}

					return &sonar.SettingsValues{
						Settings: []sonar.SettingValue{
							{Key: "sonar.coverage.jacoco.xmlReportPaths", Value: "target/site/jacoco/jacoco.xml"},
						},
					}, nil, nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Component: new(settingsTestProjectKey),
				Settings: map[string]v1alpha1.SettingParameters{
					"sonar.coverage.jacoco.xmlReportPaths": {Value: new("target/site/jacoco/jacoco.xml")},
				},
			}),
			want: want{o: managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{settingsClient: tc.client}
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
		client *fake.MockSettingsClient
		mg     *v1alpha1.Settings
		want   want
	}{
		"SetFailsForSingleSetting": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					return nil, errors.New("api error")
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{
				o:   managed.ExternalCreation{},
				err: errors.New("failed to set setting " + settingsSonarBaseURLKey + ": api error"),
			},
		},
		"SuccessfulCreateSingleSetting": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					if opt.Key != settingsSonarBaseURLKey {
						return nil, errors.New("unexpected key: " + opt.Key)
					}

					if opt.Value != "https://sonarqube.example.com" {
						return nil, errors.New("unexpected value")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{o: managed.ExternalCreation{}},
		},
		"SuccessfulCreateMultipleSettings": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					// Accept any valid setting key
					validKeys := map[string]bool{settingsSonarBaseURLKey: true, settingsSonarExclusionsKey: true}
					if !validKeys[opt.Key] {
						return nil, errors.New("unexpected key: " + opt.Key)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey:    {Value: new("https://sonarqube.example.com")},
					settingsSonarExclusionsKey: {Values: new([]string{"**/*.test.js"})},
				},
			}),
			want: want{o: managed.ExternalCreation{}},
		},
		"CreateWithComponent": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					if opt.Component != settingsTestProjectKey {
						return nil, errors.New("expected component to be 'settingsTestProjectKey'")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Component: new(settingsTestProjectKey),
				Settings: map[string]v1alpha1.SettingParameters{
					"sonar.coverage.jacoco.xmlReportPaths": {Value: new("target/site/jacoco/jacoco.xml")},
				},
			}),
			want: want{o: managed.ExternalCreation{}},
		},
		"PartialFailureReturnsAllErrors": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					// Fail on one specific key
					if opt.Key == settingsSonarExclusionsKey {
						return nil, errors.New("api error for exclusions")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey:    {Value: new("https://sonarqube.example.com")},
					settingsSonarExclusionsKey: {Values: new([]string{"**/*.test.js"})},
				},
			}),
			want: want{
				o: managed.ExternalCreation{},
				// Error should contain information about the failed setting
				err: errors.New("failed to set setting " + settingsSonarExclusionsKey + ": api error for exclusions"),
			},
		},
		"CreateWithFieldValues": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					if opt.Key != "sonar.issue.enforce.multicriteria" {
						return nil, errors.New("unexpected key: " + opt.Key)
					}

					if len(opt.FieldValues) == 0 {
						return nil, errors.New("expected field values to be set")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					"sonar.issue.enforce.multicriteria": {
						FieldValues: new(map[string]string{
							"1.ruleKey":     "squid:S1134",
							"1.resourceKey": "**/*.java",
						}),
					},
				},
			}),
			want: want{o: managed.ExternalCreation{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{settingsClient: tc.client}
			got, err := e.Create(context.Background(), tc.mg)

			controllertest.CheckSameError(t, "Create", tc.want.err, err)
			controllertest.CheckDiff(t, "Create()", tc.want.o, got)
		})
	}
}

// TestUpdate tests the Update method.
//
//nolint:maintidx // Test function complexity is acceptable for comprehensive table-driven tests
func TestUpdate(t *testing.T) {
	t.Parallel()

	type want struct {
		o   managed.ExternalUpdate
		err error
	}

	cases := map[string]struct {
		client *fake.MockSettingsClient
		mg     *v1alpha1.Settings
		want   want
	}{
		"UpdateOutOfDateSetting": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					if opt.Key != settingsSonarBaseURLKey {
						return nil, errors.New("unexpected key: " + opt.Key)
					}

					if opt.Value != "https://new-url.com" {
						return nil, errors.New("unexpected value")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsSonarBaseURLKey: {Value: new("https://new-url.com")},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							settingsSonarBaseURLKey: {Value: "https://old-url.com"},
						},
					},
				},
			},
			want: want{o: managed.ExternalUpdate{}},
		},
		"NoUpdateWhenAllSettingsUpToDate": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					return nil, errors.New("should not be called when settings are up to date")
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							settingsSonarBaseURLKey: {Value: "https://sonarqube.example.com"},
						},
					},
				},
			},
			want: want{o: managed.ExternalUpdate{}},
		},
		"ResetSettingsNotInDesiredState": {
			client: &fake.MockSettingsClient{
				ResetFn: func(opt *sonar.SettingsResetOptions) (*http.Response, error) {
					// Verify that the obsolete setting is being reset
					found := false

					for _, key := range opt.Keys {
						if key == "sonar.obsolete.setting" {
							found = true
						}
					}

					if !found {
						return nil, errors.New("expected sonar.obsolete.setting to be reset")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							settingsSonarBaseURLKey:  {Value: "https://sonarqube.example.com"},
							"sonar.obsolete.setting": {Value: "some-value"},
						},
					},
				},
			},
			want: want{o: managed.ExternalUpdate{}},
		},
		"UpdateMultipleOutOfDateSettings": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					validKeys := map[string]bool{settingsSonarBaseURLKey: true, settingsSonarExclusionsKey: true}
					if !validKeys[opt.Key] {
						return nil, errors.New("unexpected key: " + opt.Key)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsSonarBaseURLKey:    {Value: new("https://new-url.com")},
							settingsSonarExclusionsKey: {Values: new([]string{"**/*.new.js"})},
							"sonar.uptodate.setting":   {Value: new("same-value")},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							settingsSonarBaseURLKey:    {Value: "https://old-url.com"},
							settingsSonarExclusionsKey: {Values: []string{"**/*.old.js"}},
							"sonar.uptodate.setting":   {Value: "same-value"},
						},
					},
				},
			},
			want: want{o: managed.ExternalUpdate{}},
		},
		"UpdateFailsForOneSetting": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					if opt.Key == settingsSonarExclusionsKey {
						return nil, errors.New("api error for exclusions")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsSonarBaseURLKey:    {Value: new("https://new-url.com")},
							settingsSonarExclusionsKey: {Values: new([]string{"**/*.new.js"})},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							settingsSonarBaseURLKey:    {Value: "https://old-url.com"},
							settingsSonarExclusionsKey: {Values: []string{"**/*.old.js"}},
						},
					},
				},
			},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.New("failed to update setting " + settingsSonarExclusionsKey + ": api error for exclusions"),
			},
		},
		"ResetFailsForObsoleteSettings": {
			client: &fake.MockSettingsClient{
				ResetFn: func(opt *sonar.SettingsResetOptions) (*http.Response, error) {
					return nil, errors.New("api error during reset")
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Settings: map[string]v1alpha1.SettingParameters{
							settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							settingsSonarBaseURLKey:  {Value: "https://sonarqube.example.com"},
							"sonar.obsolete.setting": {Value: "some-value"},
						},
					},
				},
			},
			want: want{
				o:   managed.ExternalUpdate{},
				err: errors.New("failed to reset settings that are not in the desired state: api error during reset"),
			},
		},
		"UpdateWithComponent": {
			client: &fake.MockSettingsClient{
				SetFn: func(opt *sonar.SettingsSetOptions) (*http.Response, error) {
					if opt.Component != settingsTestProjectKey {
						return nil, errors.New("expected component to be 'settingsTestProjectKey'")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: &v1alpha1.Settings{
				ObjectMeta: metav1.ObjectMeta{Name: "test-settings"},
				Spec: v1alpha1.SettingsSpec{
					ForProvider: v1alpha1.SettingsParameters{
						Component: new(settingsTestProjectKey),
						Settings: map[string]v1alpha1.SettingParameters{
							"sonar.coverage.jacoco.xmlReportPaths": {Value: new("target/new/jacoco.xml")},
						},
					},
				},
				Status: v1alpha1.SettingsStatus{
					AtProvider: v1alpha1.SettingsObservation{
						Settings: map[string]v1alpha1.SettingObservation{
							"sonar.coverage.jacoco.xmlReportPaths": {Value: "target/old/jacoco.xml"},
						},
					},
				},
			},
			want: want{o: managed.ExternalUpdate{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{settingsClient: tc.client}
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
		client *fake.MockSettingsClient
		mg     *v1alpha1.Settings
		want   want
	}{
		"SuccessfulDelete": {
			client: &fake.MockSettingsClient{
				ResetFn: func(opt *sonar.SettingsResetOptions) (*http.Response, error) {
					// Verify all settings are being reset
					expectedKeys := map[string]bool{settingsSonarBaseURLKey: true, settingsSonarExclusionsKey: true}
					if len(opt.Keys) != len(expectedKeys) {
						return nil, errors.New("expected all settings to be reset")
					}

					for _, key := range opt.Keys {
						if !expectedKeys[key] {
							return nil, errors.New("unexpected key: " + key)
						}
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey:    {Value: new("https://sonarqube.example.com")},
					settingsSonarExclusionsKey: {Values: new([]string{"**/*.test.js"})},
				},
			}),
			want: want{o: managed.ExternalDelete{}},
		},
		"DeleteWithComponent": {
			client: &fake.MockSettingsClient{
				ResetFn: func(opt *sonar.SettingsResetOptions) (*http.Response, error) {
					if opt.Component != settingsTestProjectKey {
						return nil, errors.New("expected component to be 'settingsTestProjectKey'")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Component: new(settingsTestProjectKey),
				Settings: map[string]v1alpha1.SettingParameters{
					"sonar.coverage.jacoco.xmlReportPaths": {Value: new("target/site/jacoco/jacoco.xml")},
				},
			}),
			want: want{o: managed.ExternalDelete{}},
		},
		"DeleteResetFails": {
			client: &fake.MockSettingsClient{
				ResetFn: func(opt *sonar.SettingsResetOptions) (*http.Response, error) {
					return nil, errors.New("api error during reset")
				},
			},
			mg: newSettings(v1alpha1.SettingsParameters{
				Settings: map[string]v1alpha1.SettingParameters{
					settingsSonarBaseURLKey: {Value: new("https://sonarqube.example.com")},
				},
			}),
			want: want{
				o:   managed.ExternalDelete{},
				err: errors.Wrap(errors.New("api error during reset"), "failed to reset settings during deletion"),
			},
		},
		"DeleteEmptySettings": {
			client: &fake.MockSettingsClient{
				ResetFn: func(opt *sonar.SettingsResetOptions) (*http.Response, error) {
					if len(opt.Keys) != 0 {
						return nil, errors.New("expected no keys to reset")
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			mg:   newSettings(v1alpha1.SettingsParameters{Settings: map[string]v1alpha1.SettingParameters{}}),
			want: want{o: managed.ExternalDelete{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{settingsClient: tc.client}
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
