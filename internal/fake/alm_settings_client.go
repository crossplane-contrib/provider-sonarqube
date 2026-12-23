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
	if m.DeleteFn != nil {
		return m.DeleteFn(opt)
	}

	return nil, errNotImplemented
}

// DeleteBinding implements ALMSettingsClient.DeleteBinding.
func (m *MockALMSettingsClient) DeleteBinding(_ context.Context, opt *sonar.AlmSettingsDeleteBindingOptions) (*http.Response, error) {
	if m.DeleteBindingFn != nil {
		return m.DeleteBindingFn(opt)
	}

	return nil, errNotImplemented
}

// GetBinding implements ALMSettingsClient.GetBinding.
func (m *MockALMSettingsClient) GetBinding(_ context.Context, opt *sonar.AlmSettingsGetBindingOptions) (*sonar.AlmSettingsGetBinding, *http.Response, error) {
	if m.GetBindingFn != nil {
		return m.GetBindingFn(opt)
	}

	return nil, nil, errNotImplemented
}

// ListDefinitions implements ALMSettingsClient.ListDefinitions.
func (m *MockALMSettingsClient) ListDefinitions(_ context.Context) (*sonar.AlmSettingsListDefinitions, *http.Response, error) {
	if m.ListDefinitionsFn != nil {
		return m.ListDefinitionsFn()
	}

	return nil, nil, errNotImplemented
}

// SetAzureBinding implements ALMSettingsClient.SetAzureBinding.
func (m *MockALMSettingsClient) SetAzureBinding(_ context.Context, opt *sonar.AlmSettingsSetAzureBindingOptions) (*http.Response, error) {
	if m.SetAzureBindingFn != nil {
		return m.SetAzureBindingFn(opt)
	}

	return nil, errNotImplemented
}

// SetBitbucketBinding implements ALMSettingsClient.SetBitbucketBinding.
func (m *MockALMSettingsClient) SetBitbucketBinding(_ context.Context, opt *sonar.AlmSettingsSetBitbucketBindingOptions) (*http.Response, error) {
	if m.SetBitbucketBindingFn != nil {
		return m.SetBitbucketBindingFn(opt)
	}

	return nil, errNotImplemented
}

// SetBitbucketCloudBinding implements ALMSettingsClient.
func (m *MockALMSettingsClient) SetBitbucketCloudBinding(_ context.Context, opt *sonar.AlmSettingsSetBitbucketCloudBindingOptions) (*http.Response, error) {
	if m.SetBitbucketCloudBindingFn != nil {
		return m.SetBitbucketCloudBindingFn(opt)
	}

	return nil, errNotImplemented
}

// SetGithubBinding implements ALMSettingsClient.SetGithubBinding.
func (m *MockALMSettingsClient) SetGithubBinding(_ context.Context, opt *sonar.AlmSettingsSetGithubBindingOptions) (*http.Response, error) {
	if m.SetGithubBindingFn != nil {
		return m.SetGithubBindingFn(opt)
	}

	return nil, errNotImplemented
}

// SetGitlabBinding implements ALMSettingsClient.SetGitlabBinding.
func (m *MockALMSettingsClient) SetGitlabBinding(_ context.Context, opt *sonar.AlmSettingsSetGitlabBindingOptions) (*http.Response, error) {
	if m.SetGitlabBindingFn != nil {
		return m.SetGitlabBindingFn(opt)
	}

	return nil, errNotImplemented
}

// CreateAzure implements ALMSettingsClient.CreateAzure.
func (m *MockALMSettingsClient) CreateAzure(_ context.Context, opt *sonar.AlmSettingsCreateAzureOptions) (*http.Response, error) {
	if m.CreateAzureFn != nil {
		return m.CreateAzureFn(opt)
	}

	return nil, errNotImplemented
}

// UpdateAzure implements ALMSettingsClient.UpdateAzure.
func (m *MockALMSettingsClient) UpdateAzure(_ context.Context, opt *sonar.AlmSettingsUpdateAzureOptions) (*http.Response, error) {
	if m.UpdateAzureFn != nil {
		return m.UpdateAzureFn(opt)
	}

	return nil, errNotImplemented
}

// CreateBitbucket implements ALMSettingsClient.CreateBitbucket.
func (m *MockALMSettingsClient) CreateBitbucket(_ context.Context, opt *sonar.AlmSettingsCreateBitbucketOptions) (*http.Response, error) {
	if m.CreateBitbucketFn != nil {
		return m.CreateBitbucketFn(opt)
	}

	return nil, errNotImplemented
}

// UpdateBitbucket implements ALMSettingsClient.UpdateBitbucket.
func (m *MockALMSettingsClient) UpdateBitbucket(_ context.Context, opt *sonar.AlmSettingsUpdateBitbucketOptions) (*http.Response, error) {
	if m.UpdateBitbucketFn != nil {
		return m.UpdateBitbucketFn(opt)
	}

	return nil, errNotImplemented
}

// CreateBitbucketCloud implements ALMSettingsClient.CreateBitbucketCloud.
func (m *MockALMSettingsClient) CreateBitbucketCloud(_ context.Context, opt *sonar.AlmSettingsCreateBitbucketCloudOptions) (*http.Response, error) {
	if m.CreateBitbucketCloudFn != nil {
		return m.CreateBitbucketCloudFn(opt)
	}

	return nil, errNotImplemented
}

// UpdateBitbucketCloud implements ALMSettingsClient.UpdateBitbucketCloud.
func (m *MockALMSettingsClient) UpdateBitbucketCloud(_ context.Context, opt *sonar.AlmSettingsUpdateBitbucketCloudOptions) (*http.Response, error) {
	if m.UpdateBitbucketCloudFn != nil {
		return m.UpdateBitbucketCloudFn(opt)
	}

	return nil, errNotImplemented
}

// CreateGithub implements ALMSettingsClient.CreateGithub.
func (m *MockALMSettingsClient) CreateGithub(_ context.Context, opt *sonar.AlmSettingsCreateGithubOptions) (*http.Response, error) {
	if m.CreateGithubFn != nil {
		return m.CreateGithubFn(opt)
	}

	return nil, errNotImplemented
}

// UpdateGithub implements ALMSettingsClient.UpdateGithub.
func (m *MockALMSettingsClient) UpdateGithub(_ context.Context, opt *sonar.AlmSettingsUpdateGithubOptions) (*http.Response, error) {
	if m.UpdateGithubFn != nil {
		return m.UpdateGithubFn(opt)
	}

	return nil, errNotImplemented
}

// CreateGitlab implements ALMSettingsClient.CreateGitlab.
func (m *MockALMSettingsClient) CreateGitlab(_ context.Context, opt *sonar.AlmSettingsCreateGitlabOptions) (*http.Response, error) {
	if m.CreateGitlabFn != nil {
		return m.CreateGitlabFn(opt)
	}

	return nil, errNotImplemented
}

// UpdateGitlab implements ALMSettingsClient.UpdateGitlab.
func (m *MockALMSettingsClient) UpdateGitlab(_ context.Context, opt *sonar.AlmSettingsUpdateGitlabOptions) (*http.Response, error) {
	if m.UpdateGitlabFn != nil {
		return m.UpdateGitlabFn(opt)
	}

	return nil, errNotImplemented
}
