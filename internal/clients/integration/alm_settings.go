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

// Package integration provides clients for managing SonarQube ALM
// (Application Lifecycle Management) and webhook integration resources.
package integration

import (
	"context"
	"net/http"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
)

// ALMSettingsClient is the interface for interacting with the SonarQube ALM
// settings API, for every ALM kind.
type ALMSettingsClient interface {
	Delete(ctx context.Context, opt *sonar.AlmSettingsDeleteOptions) (*http.Response, error)
	DeleteBinding(ctx context.Context, opt *sonar.AlmSettingsDeleteBindingOptions) (*http.Response, error)
	GetBinding(ctx context.Context, opt *sonar.AlmSettingsGetBindingOptions) (*sonar.AlmSettingsGetBinding, *http.Response, error)
	ListDefinitions(ctx context.Context) (*sonar.AlmSettingsListDefinitions, *http.Response, error)
	SetAzureBinding(ctx context.Context, opt *sonar.AlmSettingsSetAzureBindingOptions) (*http.Response, error)
	SetBitbucketBinding(ctx context.Context, opt *sonar.AlmSettingsSetBitbucketBindingOptions) (*http.Response, error)
	SetBitbucketCloudBinding(ctx context.Context, opt *sonar.AlmSettingsSetBitbucketCloudBindingOptions) (*http.Response, error)
	SetGithubBinding(ctx context.Context, opt *sonar.AlmSettingsSetGithubBindingOptions) (*http.Response, error)
	SetGitlabBinding(ctx context.Context, opt *sonar.AlmSettingsSetGitlabBindingOptions) (*http.Response, error)
	CreateAzure(ctx context.Context, opt *sonar.AlmSettingsCreateAzureOptions) (*http.Response, error)
	UpdateAzure(ctx context.Context, opt *sonar.AlmSettingsUpdateAzureOptions) (*http.Response, error)
	CreateBitbucket(ctx context.Context, opt *sonar.AlmSettingsCreateBitbucketOptions) (*http.Response, error)
	UpdateBitbucket(ctx context.Context, opt *sonar.AlmSettingsUpdateBitbucketOptions) (*http.Response, error)
	CreateBitbucketCloud(ctx context.Context, opt *sonar.AlmSettingsCreateBitbucketCloudOptions) (*http.Response, error)
	UpdateBitbucketCloud(ctx context.Context, opt *sonar.AlmSettingsUpdateBitbucketCloudOptions) (*http.Response, error)
	CreateGithub(ctx context.Context, opt *sonar.AlmSettingsCreateGithubOptions) (*http.Response, error)
	UpdateGithub(ctx context.Context, opt *sonar.AlmSettingsUpdateGithubOptions) (*http.Response, error)
	CreateGitlab(ctx context.Context, opt *sonar.AlmSettingsCreateGitlabOptions) (*http.Response, error)
	UpdateGitlab(ctx context.Context, opt *sonar.AlmSettingsUpdateGitlabOptions) (*http.Response, error)
}

// NewALMSettingsClient returns the ALM settings client of the given config.
// When the observe cache is enabled, the client caches the ALM settings
// definitions in cache.Default(), so that every ALM resource of every kind
// shares one list_definitions call per TTL.
func NewALMSettingsClient(clientConfig common.Config) ALMSettingsClient {
	newClient := common.NewClient(clientConfig)

	return newCachedALMSettingsClient(newClient.AlmSettings, cache.ForConfig(clientConfig))
}
