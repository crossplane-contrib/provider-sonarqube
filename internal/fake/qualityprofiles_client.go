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

package fake

import (
	"context"
	"net/http"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
)

// MockQualityProfilesClient is a mock implementation of the
// QualityProfilesClient interface.
type MockQualityProfilesClient struct {
	ActivateRuleFn   func(opt *sonar.QualityprofilesActivateRuleOptions) (resp *http.Response, err error)
	AddProjectFn     func(opt *sonar.QualityprofilesAddProjectOptions) (resp *http.Response, err error)
	ChangeParentFn   func(opt *sonar.QualityprofilesChangeParentOptions) (resp *http.Response, err error)
	CreateFn         func(opt *sonar.QualityprofilesCreateOptions) (v *sonar.QualityprofilesCreate, resp *http.Response, err error)
	DeactivateRuleFn func(opt *sonar.QualityprofilesDeactivateRuleOptions) (resp *http.Response, err error)
	DeleteFn         func(opt *sonar.QualityprofilesDeleteOptions) (resp *http.Response, err error)
	InheritanceFn    func(opt *sonar.QualityprofilesInheritanceOptions) (v *sonar.QualityprofilesInheritance, resp *http.Response, err error)
	RenameFn         func(opt *sonar.QualityprofilesRenameOptions) (resp *http.Response, err error)
	SearchFn         func(opt *sonar.QualityprofilesSearchOptions) (v *sonar.QualityprofilesSearch, resp *http.Response, err error)
	SetDefaultFn     func(opt *sonar.QualityprofilesSetDefaultOptions) (resp *http.Response, err error)
	ShowFn           func(opt *sonar.QualityprofilesShowOptions) (v *sonar.QualityprofilesShow, resp *http.Response, err error)
}

// Ensure MockQualityProfilesClient implements QualityProfilesClient.
var _ instance.QualityProfilesClient = &MockQualityProfilesClient{}

// ActivateRule implements QualityProfilesClient.ActivateRule.
func (m *MockQualityProfilesClient) ActivateRule(_ context.Context, opt *sonar.QualityprofilesActivateRuleOptions) (resp *http.Response, err error) {
	return respond(m.ActivateRuleFn, opt)
}

// AddProject implements QualityProfilesClient.AddProject.
func (m *MockQualityProfilesClient) AddProject(_ context.Context, opt *sonar.QualityprofilesAddProjectOptions) (resp *http.Response, err error) {
	return respond(m.AddProjectFn, opt)
}

// ChangeParent implements QualityProfilesClient.ChangeParent.
func (m *MockQualityProfilesClient) ChangeParent(_ context.Context, opt *sonar.QualityprofilesChangeParentOptions) (resp *http.Response, err error) {
	return respond(m.ChangeParentFn, opt)
}

// Create implements QualityProfilesClient.Create.
func (m *MockQualityProfilesClient) Create(_ context.Context, opt *sonar.QualityprofilesCreateOptions) (v *sonar.QualityprofilesCreate, resp *http.Response, err error) {
	return result(m.CreateFn, opt)
}

// DeactivateRule implements QualityProfilesClient.DeactivateRule.
func (m *MockQualityProfilesClient) DeactivateRule(_ context.Context, opt *sonar.QualityprofilesDeactivateRuleOptions) (resp *http.Response, err error) {
	return respond(m.DeactivateRuleFn, opt)
}

// Delete implements QualityProfilesClient.Delete.
func (m *MockQualityProfilesClient) Delete(_ context.Context, opt *sonar.QualityprofilesDeleteOptions) (resp *http.Response, err error) {
	return respond(m.DeleteFn, opt)
}

// Inheritance implements QualityProfilesClient.Inheritance.
func (m *MockQualityProfilesClient) Inheritance(_ context.Context, opt *sonar.QualityprofilesInheritanceOptions) (v *sonar.QualityprofilesInheritance, resp *http.Response, err error) {
	return result(m.InheritanceFn, opt)
}

// Rename implements QualityProfilesClient.Rename.
func (m *MockQualityProfilesClient) Rename(_ context.Context, opt *sonar.QualityprofilesRenameOptions) (resp *http.Response, err error) {
	return respond(m.RenameFn, opt)
}

// Search implements QualityProfilesClient.Search.
func (m *MockQualityProfilesClient) Search(_ context.Context, opt *sonar.QualityprofilesSearchOptions) (v *sonar.QualityprofilesSearch, resp *http.Response, err error) {
	return result(m.SearchFn, opt)
}

// SetDefault implements QualityProfilesClient.SetDefault.
func (m *MockQualityProfilesClient) SetDefault(_ context.Context, opt *sonar.QualityprofilesSetDefaultOptions) (resp *http.Response, err error) {
	return respond(m.SetDefaultFn, opt)
}

// Show implements QualityProfilesClient.Show.
func (m *MockQualityProfilesClient) Show(_ context.Context, opt *sonar.QualityprofilesShowOptions) (v *sonar.QualityprofilesShow, resp *http.Response, err error) {
	return result(m.ShowFn, opt)
}
