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

	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
)

// MockPermissionsTemplatesClient is a mock implementation of the
// iam.PermissionsTemplatesClient interface.
type MockPermissionsTemplatesClient struct {
	AddGroupFn             func(*sonar.PermissionsAddGroupToTemplateOptions) (*http.Response, error)
	AddProjectCreatorFn    func(*sonar.PermissionsAddProjectCreatorToTemplateOptions) (*http.Response, error)
	AddUserFn              func(*sonar.PermissionsAddUserToTemplateOptions) (*http.Response, error)
	CreateFn               func(*sonar.PermissionsCreateTemplateOptions) (*sonar.PermissionsCreateTemplate, *http.Response, error)
	DeleteFn               func(*sonar.PermissionsDeleteTemplateOptions) (*http.Response, error)
	RemoveGroupFn          func(*sonar.PermissionsRemoveGroupFromTemplateOptions) (*http.Response, error)
	RemoveProjectCreatorFn func(*sonar.PermissionsRemoveProjectCreatorFromTemplateOptions) (*http.Response, error)
	RemoveUserFn           func(*sonar.PermissionsRemoveUserFromTemplateOptions) (*http.Response, error)
	SearchFn               func(*sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error)
	SetDefaultFn           func(*sonar.PermissionsSetDefaultTemplateOptions) (*http.Response, error)
	TemplateGroupsFn       func(*sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error)
	TemplateUsersFn        func(*sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error)
	UpdateTemplateFn       func(*sonar.PermissionsUpdateTemplateOptions) (*sonar.PermissionsUpdateTemplate, *http.Response, error)
}

// Ensure MockPermissionsTemplatesClient implements PermissionsTemplatesClient.
var _ iam.PermissionsTemplatesClient = &MockPermissionsTemplatesClient{}

// AddGroupToTemplate implements PermissionsTemplatesClient.AddGroupToTemplate.
func (m *MockPermissionsTemplatesClient) AddGroupToTemplate(_ context.Context, opt *sonar.PermissionsAddGroupToTemplateOptions) (*http.Response, error) {
	return respond(m.AddGroupFn, opt)
}

// AddProjectCreatorToTemplate implements
// PermissionsTemplatesClient.AddProjectCreatorToTemplate.
func (m *MockPermissionsTemplatesClient) AddProjectCreatorToTemplate(_ context.Context, opt *sonar.PermissionsAddProjectCreatorToTemplateOptions) (*http.Response, error) {
	return respond(m.AddProjectCreatorFn, opt)
}

// AddUserToTemplate implements PermissionsTemplatesClient.AddUserToTemplate.
func (m *MockPermissionsTemplatesClient) AddUserToTemplate(_ context.Context, opt *sonar.PermissionsAddUserToTemplateOptions) (*http.Response, error) {
	return respond(m.AddUserFn, opt)
}

// CreateTemplate implements PermissionsTemplatesClient.CreateTemplate.
func (m *MockPermissionsTemplatesClient) CreateTemplate(_ context.Context, opt *sonar.PermissionsCreateTemplateOptions) (*sonar.PermissionsCreateTemplate, *http.Response, error) {
	return result(m.CreateFn, opt)
}

// DeleteTemplate implements PermissionsTemplatesClient.DeleteTemplate.
func (m *MockPermissionsTemplatesClient) DeleteTemplate(_ context.Context, opt *sonar.PermissionsDeleteTemplateOptions) (*http.Response, error) {
	return respond(m.DeleteFn, opt)
}

// RemoveGroupFromTemplate implements
// PermissionsTemplatesClient.RemoveGroupFromTemplate.
func (m *MockPermissionsTemplatesClient) RemoveGroupFromTemplate(_ context.Context, opt *sonar.PermissionsRemoveGroupFromTemplateOptions) (*http.Response, error) {
	return respond(m.RemoveGroupFn, opt)
}

// RemoveProjectCreatorFromTemplate implements
// PermissionsTemplatesClient.RemoveProjectCreatorFromTemplate.
func (m *MockPermissionsTemplatesClient) RemoveProjectCreatorFromTemplate(_ context.Context, opt *sonar.PermissionsRemoveProjectCreatorFromTemplateOptions) (*http.Response, error) {
	return respond(m.RemoveProjectCreatorFn, opt)
}

// RemoveUserFromTemplate implements
// PermissionsTemplatesClient.RemoveUserFromTemplate.
func (m *MockPermissionsTemplatesClient) RemoveUserFromTemplate(_ context.Context, opt *sonar.PermissionsRemoveUserFromTemplateOptions) (*http.Response, error) {
	return respond(m.RemoveUserFn, opt)
}

// SearchTemplates implements PermissionsTemplatesClient.SearchTemplates.
func (m *MockPermissionsTemplatesClient) SearchTemplates(_ context.Context, opt *sonar.PermissionsSearchTemplatesOptions) (*sonar.PermissionsSearchTemplates, *http.Response, error) {
	return result(m.SearchFn, opt)
}

// SetDefaultTemplate implements PermissionsTemplatesClient.SetDefaultTemplate.
func (m *MockPermissionsTemplatesClient) SetDefaultTemplate(_ context.Context, opt *sonar.PermissionsSetDefaultTemplateOptions) (*http.Response, error) {
	return respond(m.SetDefaultFn, opt)
}

// TemplateGroups implements PermissionsTemplatesClient.TemplateGroups.
func (m *MockPermissionsTemplatesClient) TemplateGroups(_ context.Context, opt *sonar.PermissionsTemplateGroupsOptions) (*sonar.PermissionsTemplateGroups, *http.Response, error) {
	return result(m.TemplateGroupsFn, opt)
}

// TemplateUsers implements PermissionsTemplatesClient.TemplateUsers.
func (m *MockPermissionsTemplatesClient) TemplateUsers(_ context.Context, opt *sonar.PermissionsTemplateUsersOptions) (*sonar.PermissionsTemplateUsers, *http.Response, error) {
	return result(m.TemplateUsersFn, opt)
}

// UpdateTemplate implements PermissionsTemplatesClient.UpdateTemplate.
func (m *MockPermissionsTemplatesClient) UpdateTemplate(_ context.Context, opt *sonar.PermissionsUpdateTemplateOptions) (*sonar.PermissionsUpdateTemplate, *http.Response, error) {
	return result(m.UpdateTemplateFn, opt)
}
