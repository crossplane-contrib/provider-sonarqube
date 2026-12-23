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

// MockProjectsClient is a mock implementation of the ProjectsClient interface.
type MockProjectsClient struct {
	CreateFn            func(opt *sonar.ProjectsCreateOptions) (*sonar.ProjectsCreate, *http.Response, error)
	DeleteFn            func(opt *sonar.ProjectsDeleteOptions) (*http.Response, error)
	GetContainsAiCodeFn func(opt *sonar.ProjectsProjectOptions) (*sonar.ProjectsContainsAiCode, *http.Response, error)
	SetContainsAiCodeFn func(opt *sonar.ProjectsSetContainsAiCodeOptions) (*http.Response, error)
	SearchFn            func(opt *sonar.ProjectsSearchOptions) (*sonar.ProjectsSearch, *http.Response, error)
	UpdateVisibilityFn  func(opt *sonar.ProjectsUpdateVisibilityOptions) (*http.Response, error)
}

// Ensure MockProjectsClient implements ProjectsClient.
var _ instance.ProjectsClient = &MockProjectsClient{}

// Create implements ProjectsClient.Create.
func (m *MockProjectsClient) Create(_ context.Context, opt *sonar.ProjectsCreateOptions) (*sonar.ProjectsCreate, *http.Response, error) {
	return result(m.CreateFn, opt)
}

// Delete implements ProjectsClient.Delete.
func (m *MockProjectsClient) Delete(_ context.Context, opt *sonar.ProjectsDeleteOptions) (*http.Response, error) {
	return respond(m.DeleteFn, opt)
}

// Search implements ProjectsClient.Search.
func (m *MockProjectsClient) Search(_ context.Context, opt *sonar.ProjectsSearchOptions) (*sonar.ProjectsSearch, *http.Response, error) {
	return result(m.SearchFn, opt)
}

// UpdateVisibility implements ProjectsClient.UpdateVisibility.
func (m *MockProjectsClient) UpdateVisibility(_ context.Context, opt *sonar.ProjectsUpdateVisibilityOptions) (*http.Response, error) {
	return respond(m.UpdateVisibilityFn, opt)
}

// GetContainsAiCode implements ProjectsClient.GetContainsAiCode.
func (m *MockProjectsClient) GetContainsAiCode(_ context.Context, opt *sonar.ProjectsProjectOptions) (*sonar.ProjectsContainsAiCode, *http.Response, error) {
	return result(m.GetContainsAiCodeFn, opt)
}

// SetContainsAiCode implements ProjectsClient.SetContainsAiCode.
func (m *MockProjectsClient) SetContainsAiCode(_ context.Context, opt *sonar.ProjectsSetContainsAiCodeOptions) (*http.Response, error) {
	return respond(m.SetContainsAiCodeFn, opt)
}
