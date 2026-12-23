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

	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
)

// MockALMSettingsClient is a mock implementation of the ALMSettingsClient
// interface.
type MockALMSettingsClient struct {
	DeleteFn                   func(opt *sonar.AlmSettingsDeleteOptions) (*http.Response, error)
	DeleteBindingFn            func(opt *sonar.AlmSettingsDeleteBindingOptions) (*http.Response, error)
	GetBindingFn               func(opt *sonar.AlmSettingsGetBindingOptions) (*sonar.AlmSettingsGetBinding, *http.Response, error)
	ListDefinitionsFn          func() (*sonar.AlmSettingsListDefinitions, *http.Response, error)
	SetAzureBindingFn          func(opt *sonar.AlmSettingsSetAzureBindingOptions) (*http.Response, error)
	SetBitbucketBindingFn      func(opt *sonar.AlmSettingsSetBitbucketBindingOptions) (*http.Response, error)
	SetBitbucketCloudBindingFn func(opt *sonar.AlmSettingsSetBitbucketCloudBindingOptions) (*http.Response, error)
	SetGithubBindingFn         func(opt *sonar.AlmSettingsSetGithubBindingOptions) (*http.Response, error)
	SetGitlabBindingFn         func(opt *sonar.AlmSettingsSetGitlabBindingOptions) (*http.Response, error)
	CreateAzureFn              func(opt *sonar.AlmSettingsCreateAzureOptions) (*http.Response, error)
	UpdateAzureFn              func(opt *sonar.AlmSettingsUpdateAzureOptions) (*http.Response, error)
	CreateBitbucketFn          func(opt *sonar.AlmSettingsCreateBitbucketOptions) (*http.Response, error)
	UpdateBitbucketFn          func(opt *sonar.AlmSettingsUpdateBitbucketOptions) (*http.Response, error)
	CreateBitbucketCloudFn     func(opt *sonar.AlmSettingsCreateBitbucketCloudOptions) (*http.Response, error)
	UpdateBitbucketCloudFn     func(opt *sonar.AlmSettingsUpdateBitbucketCloudOptions) (*http.Response, error)
	CreateGithubFn             func(opt *sonar.AlmSettingsCreateGithubOptions) (*http.Response, error)
	UpdateGithubFn             func(opt *sonar.AlmSettingsUpdateGithubOptions) (*http.Response, error)
	CreateGitlabFn             func(opt *sonar.AlmSettingsCreateGitlabOptions) (*http.Response, error)
	UpdateGitlabFn             func(opt *sonar.AlmSettingsUpdateGitlabOptions) (*http.Response, error)
}

// Ensure MockALMSettingsClient implements ALMSettingsClient.
var _ integration.ALMSettingsClient = &MockALMSettingsClient{}

// Delete implements ALMSettingsClient.Delete.
func (m *MockALMSettingsClient) Delete(_ context.Context, opt *sonar.AlmSettingsDeleteOptions) (*http.Response, error) {
	return respond(m.DeleteFn, opt)
}

// DeleteBinding implements ALMSettingsClient.DeleteBinding.
func (m *MockALMSettingsClient) DeleteBinding(_ context.Context, opt *sonar.AlmSettingsDeleteBindingOptions) (*http.Response, error) {
	return respond(m.DeleteBindingFn, opt)
}

// GetBinding implements ALMSettingsClient.GetBinding.
func (m *MockALMSettingsClient) GetBinding(_ context.Context, opt *sonar.AlmSettingsGetBindingOptions) (*sonar.AlmSettingsGetBinding, *http.Response, error) {
	return result(m.GetBindingFn, opt)
}

// ListDefinitions implements ALMSettingsClient.ListDefinitions.
func (m *MockALMSettingsClient) ListDefinitions(_ context.Context) (*sonar.AlmSettingsListDefinitions, *http.Response, error) {
	return result0(m.ListDefinitionsFn)
}

// SetAzureBinding implements ALMSettingsClient.SetAzureBinding.
func (m *MockALMSettingsClient) SetAzureBinding(_ context.Context, opt *sonar.AlmSettingsSetAzureBindingOptions) (*http.Response, error) {
	return respond(m.SetAzureBindingFn, opt)
}

// SetBitbucketBinding implements ALMSettingsClient.SetBitbucketBinding.
func (m *MockALMSettingsClient) SetBitbucketBinding(_ context.Context, opt *sonar.AlmSettingsSetBitbucketBindingOptions) (*http.Response, error) {
	return respond(m.SetBitbucketBindingFn, opt)
}

// SetBitbucketCloudBinding implements ALMSettingsClient.
func (m *MockALMSettingsClient) SetBitbucketCloudBinding(_ context.Context, opt *sonar.AlmSettingsSetBitbucketCloudBindingOptions) (*http.Response, error) {
	return respond(m.SetBitbucketCloudBindingFn, opt)
}

// SetGithubBinding implements ALMSettingsClient.SetGithubBinding.
func (m *MockALMSettingsClient) SetGithubBinding(_ context.Context, opt *sonar.AlmSettingsSetGithubBindingOptions) (*http.Response, error) {
	return respond(m.SetGithubBindingFn, opt)
}

// SetGitlabBinding implements ALMSettingsClient.SetGitlabBinding.
func (m *MockALMSettingsClient) SetGitlabBinding(_ context.Context, opt *sonar.AlmSettingsSetGitlabBindingOptions) (*http.Response, error) {
	return respond(m.SetGitlabBindingFn, opt)
}

// CreateAzure implements ALMSettingsClient.CreateAzure.
func (m *MockALMSettingsClient) CreateAzure(_ context.Context, opt *sonar.AlmSettingsCreateAzureOptions) (*http.Response, error) {
	return respond(m.CreateAzureFn, opt)
}

// UpdateAzure implements ALMSettingsClient.UpdateAzure.
func (m *MockALMSettingsClient) UpdateAzure(_ context.Context, opt *sonar.AlmSettingsUpdateAzureOptions) (*http.Response, error) {
	return respond(m.UpdateAzureFn, opt)
}

// CreateBitbucket implements ALMSettingsClient.CreateBitbucket.
func (m *MockALMSettingsClient) CreateBitbucket(_ context.Context, opt *sonar.AlmSettingsCreateBitbucketOptions) (*http.Response, error) {
	return respond(m.CreateBitbucketFn, opt)
}

// UpdateBitbucket implements ALMSettingsClient.UpdateBitbucket.
func (m *MockALMSettingsClient) UpdateBitbucket(_ context.Context, opt *sonar.AlmSettingsUpdateBitbucketOptions) (*http.Response, error) {
	return respond(m.UpdateBitbucketFn, opt)
}

// CreateBitbucketCloud implements ALMSettingsClient.CreateBitbucketCloud.
func (m *MockALMSettingsClient) CreateBitbucketCloud(_ context.Context, opt *sonar.AlmSettingsCreateBitbucketCloudOptions) (*http.Response, error) {
	return respond(m.CreateBitbucketCloudFn, opt)
}

// UpdateBitbucketCloud implements ALMSettingsClient.UpdateBitbucketCloud.
func (m *MockALMSettingsClient) UpdateBitbucketCloud(_ context.Context, opt *sonar.AlmSettingsUpdateBitbucketCloudOptions) (*http.Response, error) {
	return respond(m.UpdateBitbucketCloudFn, opt)
}

// CreateGithub implements ALMSettingsClient.CreateGithub.
func (m *MockALMSettingsClient) CreateGithub(_ context.Context, opt *sonar.AlmSettingsCreateGithubOptions) (*http.Response, error) {
	return respond(m.CreateGithubFn, opt)
}

// UpdateGithub implements ALMSettingsClient.UpdateGithub.
func (m *MockALMSettingsClient) UpdateGithub(_ context.Context, opt *sonar.AlmSettingsUpdateGithubOptions) (*http.Response, error) {
	return respond(m.UpdateGithubFn, opt)
}

// CreateGitlab implements ALMSettingsClient.CreateGitlab.
func (m *MockALMSettingsClient) CreateGitlab(_ context.Context, opt *sonar.AlmSettingsCreateGitlabOptions) (*http.Response, error) {
	return respond(m.CreateGitlabFn, opt)
}

// UpdateGitlab implements ALMSettingsClient.UpdateGitlab.
func (m *MockALMSettingsClient) UpdateGitlab(_ context.Context, opt *sonar.AlmSettingsUpdateGitlabOptions) (*http.Response, error) {
	return respond(m.UpdateGitlabFn, opt)
}
