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

// MockPortfoliosClient is a mock implementation of the
// PortfoliosClient interface.
type MockPortfoliosClient struct {
	AddApplicationFn           func(opt *sonar.ViewsAddApplicationOptions) (*http.Response, error)
	AddApplicationBranchFn     func(opt *sonar.ViewsAddApplicationBranchOptions) (*http.Response, error)
	AddPortfolioFn             func(opt *sonar.ViewsAddPortfolioOptions) (*http.Response, error)
	AddProjectFn               func(opt *sonar.ViewsAddProjectOptions) (*http.Response, error)
	AddProjectBranchFn         func(opt *sonar.ViewsAddProjectBranchOptions) (*http.Response, error)
	CreateFn                   func(opt *sonar.ViewsCreateOptions) (*http.Response, error)
	DeleteFn                   func(opt *sonar.ViewsDeleteOptions) (*http.Response, error)
	MoveFn                     func(opt *sonar.ViewsMoveOptions) (*http.Response, error)
	RemoveApplicationFn        func(opt *sonar.ViewsRemoveApplicationOptions) (*http.Response, error)
	RemoveApplicationBranchFn  func(opt *sonar.ViewsRemoveApplicationBranchOptions) (*http.Response, error)
	RemovePortfolioFn          func(opt *sonar.ViewsRemovePortfolioOptions) (*http.Response, error)
	RemoveProjectFn            func(opt *sonar.ViewsRemoveProjectOptions) (*http.Response, error)
	RemoveProjectBranchFn      func(opt *sonar.ViewsRemoveProjectBranchOptions) (*http.Response, error)
	SetManualModeFn            func(opt *sonar.ViewsSetManualModeOptions) (*http.Response, error)
	SetNoneModeFn              func(opt *sonar.ViewsSetNoneModeOptions) (*http.Response, error)
	SetRegexpModeFn            func(opt *sonar.ViewsSetRegexpModeOptions) (*http.Response, error)
	SetRemainingProjectsModeFn func(opt *sonar.ViewsSetRemainingProjectsModeOptions) (*http.Response, error)
	SetTagsModeFn              func(opt *sonar.ViewsSetTagsModeOptions) (*http.Response, error)
	ShowFn                     func(opt *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error)
	UpdateFn                   func(opt *sonar.ViewsUpdateOptions) (*http.Response, error)
}

// Ensure MockPortfoliosClient implements PortfoliosClient.
var _ instance.PortfoliosClient = &MockPortfoliosClient{}

// AddApplication implements PortfoliosClient.AddApplication.
func (m *MockPortfoliosClient) AddApplication(_ context.Context, opt *sonar.ViewsAddApplicationOptions) (*http.Response, error) {
	return respond(m.AddApplicationFn, opt)
}

// AddApplicationBranch implements PortfoliosClient.AddApplicationBranch.
func (m *MockPortfoliosClient) AddApplicationBranch(_ context.Context, opt *sonar.ViewsAddApplicationBranchOptions) (*http.Response, error) {
	return respond(m.AddApplicationBranchFn, opt)
}

// AddPortfolio implements PortfoliosClient.AddPortfolio.
func (m *MockPortfoliosClient) AddPortfolio(_ context.Context, opt *sonar.ViewsAddPortfolioOptions) (*http.Response, error) {
	return respond(m.AddPortfolioFn, opt)
}

// AddProject implements PortfoliosClient.AddProject.
func (m *MockPortfoliosClient) AddProject(_ context.Context, opt *sonar.ViewsAddProjectOptions) (*http.Response, error) {
	return respond(m.AddProjectFn, opt)
}

// AddProjectBranch implements PortfoliosClient.AddProjectBranch.
func (m *MockPortfoliosClient) AddProjectBranch(_ context.Context, opt *sonar.ViewsAddProjectBranchOptions) (*http.Response, error) {
	return respond(m.AddProjectBranchFn, opt)
}

// Create implements PortfoliosClient.Create.
func (m *MockPortfoliosClient) Create(_ context.Context, opt *sonar.ViewsCreateOptions) (*http.Response, error) {
	return respond(m.CreateFn, opt)
}

// Delete implements PortfoliosClient.Delete.
func (m *MockPortfoliosClient) Delete(_ context.Context, opt *sonar.ViewsDeleteOptions) (*http.Response, error) {
	return respond(m.DeleteFn, opt)
}

// Move implements PortfoliosClient.Move.
func (m *MockPortfoliosClient) Move(_ context.Context, opt *sonar.ViewsMoveOptions) (*http.Response, error) {
	return respond(m.MoveFn, opt)
}

// RemoveApplication implements PortfoliosClient.RemoveApplication.
func (m *MockPortfoliosClient) RemoveApplication(_ context.Context, opt *sonar.ViewsRemoveApplicationOptions) (*http.Response, error) {
	return respond(m.RemoveApplicationFn, opt)
}

// RemoveApplicationBranch implements PortfoliosClient.RemoveApplicationBranch.
func (m *MockPortfoliosClient) RemoveApplicationBranch(_ context.Context, opt *sonar.ViewsRemoveApplicationBranchOptions) (*http.Response, error) {
	return respond(m.RemoveApplicationBranchFn, opt)
}

// RemovePortfolio implements PortfoliosClient.RemovePortfolio.
func (m *MockPortfoliosClient) RemovePortfolio(_ context.Context, opt *sonar.ViewsRemovePortfolioOptions) (*http.Response, error) {
	return respond(m.RemovePortfolioFn, opt)
}

// RemoveProject implements PortfoliosClient.RemoveProject.
func (m *MockPortfoliosClient) RemoveProject(_ context.Context, opt *sonar.ViewsRemoveProjectOptions) (*http.Response, error) {
	return respond(m.RemoveProjectFn, opt)
}

// RemoveProjectBranch implements PortfoliosClient.RemoveProjectBranch.
func (m *MockPortfoliosClient) RemoveProjectBranch(_ context.Context, opt *sonar.ViewsRemoveProjectBranchOptions) (*http.Response, error) {
	return respond(m.RemoveProjectBranchFn, opt)
}

// SetManualMode implements PortfoliosClient.SetManualMode.
func (m *MockPortfoliosClient) SetManualMode(_ context.Context, opt *sonar.ViewsSetManualModeOptions) (*http.Response, error) {
	return respond(m.SetManualModeFn, opt)
}

// SetNoneMode implements PortfoliosClient.SetNoneMode.
func (m *MockPortfoliosClient) SetNoneMode(_ context.Context, opt *sonar.ViewsSetNoneModeOptions) (*http.Response, error) {
	return respond(m.SetNoneModeFn, opt)
}

// SetRegexpMode implements PortfoliosClient.SetRegexpMode.
func (m *MockPortfoliosClient) SetRegexpMode(_ context.Context, opt *sonar.ViewsSetRegexpModeOptions) (*http.Response, error) {
	return respond(m.SetRegexpModeFn, opt)
}

// SetRemainingProjectsMode implements
// PortfoliosClient.SetRemainingProjectsMode.
func (m *MockPortfoliosClient) SetRemainingProjectsMode(_ context.Context, opt *sonar.ViewsSetRemainingProjectsModeOptions) (*http.Response, error) {
	return respond(m.SetRemainingProjectsModeFn, opt)
}

// SetTagsMode implements PortfoliosClient.SetTagsMode.
func (m *MockPortfoliosClient) SetTagsMode(_ context.Context, opt *sonar.ViewsSetTagsModeOptions) (*http.Response, error) {
	return respond(m.SetTagsModeFn, opt)
}

// Show implements PortfoliosClient.Show.
func (m *MockPortfoliosClient) Show(_ context.Context, opt *sonar.ViewsShowOptions) (*sonar.ViewDetails, *http.Response, error) {
	return result(m.ShowFn, opt)
}

// Update implements PortfoliosClient.Update.
func (m *MockPortfoliosClient) Update(_ context.Context, opt *sonar.ViewsUpdateOptions) (*http.Response, error) {
	return respond(m.UpdateFn, opt)
}
