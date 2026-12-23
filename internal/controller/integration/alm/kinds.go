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

package alm

import (
	"context"
	"net/http"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
)

// Keys of the credentials in the connection secret.
const (
	// tokenKey is the key of the personal access token.
	tokenKey = "token"
	// clientSecretKey is the key of the OAuth or GitHub App client secret.
	clientSecretKey = "clientSecret"
	// privateKeyKey is the key of the GitHub App private key.
	privateKeyKey = "privateKey"
	// webhookSecretKey is the key of the GitHub App webhook secret.
	webhookSecretKey = "webhookSecret"
)

// clientSecretLabel names the client secret in errors.
const clientSecretLabel = "client secret"

// find returns the first definition with the given key.
func find[D any](definitions []D, key string, keyOf func(D) string) (definition D, found bool) {
	for _, definition := range definitions {
		if keyOf(definition) == key {
			return definition, true
		}
	}

	return definition, false
}

// tokenKind describes a kind of ALM reached at a URL with a personal access
// token.
type tokenKind[T resource.ModernManaged] struct {
	gvk    schema.GroupVersionKind
	object T
	list   resource.ManagedList
	// access returns the spec and the status of the resource.
	access func(setting T) (*v1alpha1.ALMCommonParameters, *v1alpha1.ALMCommonObservation)
	// find returns the definition with the given key.
	find func(definitions *sonar.AlmSettingsListDefinitions, key string) (definition v1alpha1.ALMCommonObservation, found bool)
	// create creates an ALM setting.
	create func(ctx context.Context, settings integration.ALMSettingsClient, key, url, token string) (*http.Response, error)
	// update updates the ALM setting with the given key, and renames it when
	// newKey is not empty.
	update func(ctx context.Context, settings integration.ALMSettingsClient, key, newKey, url, token string) (*http.Response, error)
}

// kind returns the kind described by k.
func (k tokenKind[T]) kind() kind[T] {
	spec := func(setting T) *v1alpha1.ALMCommonParameters {
		parameters, _ := k.access(setting)

		return parameters
	}

	return kind[T]{
		gvk:    k.gvk,
		object: k.object,
		list:   k.list,
		key:    func(setting T) string { return spec(setting).Key },
		credentials: func(setting T) []credential {
			return []credential{{label: "personal access token", connectionKey: tokenKey, ref: spec(setting).PersonalAccessTokenSecretRef}}
		},
		observe: func(setting T, definitions *sonar.AlmSettingsListDefinitions, key string) (found, upToDate bool) {
			definition, found := k.find(definitions, key)
			if !found {
				return false, false
			}

			parameters, status := k.access(setting)
			*status = definition

			return true, parameters.Key == definition.Key && parameters.URL == definition.URL
		},
		create: func(ctx context.Context, settings integration.ALMSettingsClient, setting T, values credentialValues) (*http.Response, error) {
			return k.create(ctx, settings, spec(setting).Key, spec(setting).URL, values[tokenKey])
		},
		update: func(ctx context.Context, settings integration.ALMSettingsClient, setting T, key, newKey string, values credentialValues) (*http.Response, error) {
			return k.update(ctx, settings, key, newKey, spec(setting).URL, values[tokenKey])
		},
	}
}

// azure returns the Azure DevOps kind.
func azure() kind[*v1alpha1.ALMAzure] { //nolint:dupl // Bound to distinct SonarQube API types.
	return tokenKind[*v1alpha1.ALMAzure]{
		gvk:    v1alpha1.ALMAzureGroupVersionKind,
		object: &v1alpha1.ALMAzure{},
		list:   &v1alpha1.ALMAzureList{},
		access: func(setting *v1alpha1.ALMAzure) (*v1alpha1.ALMCommonParameters, *v1alpha1.ALMCommonObservation) {
			return &setting.Spec.ForProvider.ALMCommonParameters, &setting.Status.AtProvider.ALMCommonObservation
		},
		find: func(definitions *sonar.AlmSettingsListDefinitions, key string) (v1alpha1.ALMCommonObservation, bool) {
			definition, found := find(definitions.Azure, key, func(definition sonar.AzureDefinition) string { return definition.Key })

			return v1alpha1.ALMCommonObservation(definition), found
		},
		create: func(ctx context.Context, settings integration.ALMSettingsClient, key, url, token string) (*http.Response, error) {
			return settings.CreateAzure(ctx, &sonar.AlmSettingsCreateAzureOptions{Key: key, URL: url, PersonalAccessToken: token})
		},
		update: func(ctx context.Context, settings integration.ALMSettingsClient, key, newKey, url, token string) (*http.Response, error) {
			return settings.UpdateAzure(ctx, &sonar.AlmSettingsUpdateAzureOptions{Key: key, NewKey: newKey, URL: url, PersonalAccessToken: token})
		},
	}.kind()
}

// bitbucket returns the Bitbucket Server kind.
func bitbucket() kind[*v1alpha1.ALMBitbucket] { //nolint:dupl // Bound to distinct SonarQube API types.
	return tokenKind[*v1alpha1.ALMBitbucket]{
		gvk:    v1alpha1.ALMBitbucketGroupVersionKind,
		object: &v1alpha1.ALMBitbucket{},
		list:   &v1alpha1.ALMBitbucketList{},
		access: func(setting *v1alpha1.ALMBitbucket) (*v1alpha1.ALMCommonParameters, *v1alpha1.ALMCommonObservation) {
			return &setting.Spec.ForProvider.ALMCommonParameters, &setting.Status.AtProvider.ALMCommonObservation
		},
		find: func(definitions *sonar.AlmSettingsListDefinitions, key string) (v1alpha1.ALMCommonObservation, bool) {
			definition, found := find(definitions.Bitbucket, key, func(definition sonar.BitbucketDefinition) string { return definition.Key })

			return v1alpha1.ALMCommonObservation(definition), found
		},
		create: func(ctx context.Context, settings integration.ALMSettingsClient, key, url, token string) (*http.Response, error) {
			return settings.CreateBitbucket(ctx, &sonar.AlmSettingsCreateBitbucketOptions{Key: key, URL: url, PersonalAccessToken: token})
		},
		update: func(ctx context.Context, settings integration.ALMSettingsClient, key, newKey, url, token string) (*http.Response, error) {
			return settings.UpdateBitbucket(ctx, &sonar.AlmSettingsUpdateBitbucketOptions{Key: key, NewKey: newKey, URL: url, PersonalAccessToken: token})
		},
	}.kind()
}

// gitLab returns the GitLab kind.
func gitLab() kind[*v1alpha1.ALMGitLab] { //nolint:dupl // Bound to distinct SonarQube API types.
	return tokenKind[*v1alpha1.ALMGitLab]{
		gvk:    v1alpha1.ALMGitLabGroupVersionKind,
		object: &v1alpha1.ALMGitLab{},
		list:   &v1alpha1.ALMGitLabList{},
		access: func(setting *v1alpha1.ALMGitLab) (*v1alpha1.ALMCommonParameters, *v1alpha1.ALMCommonObservation) {
			return &setting.Spec.ForProvider.ALMCommonParameters, &setting.Status.AtProvider.ALMCommonObservation
		},
		find: func(definitions *sonar.AlmSettingsListDefinitions, key string) (v1alpha1.ALMCommonObservation, bool) {
			definition, found := find(definitions.Gitlab, key, func(definition sonar.GitlabDefinition) string { return definition.Key })

			return v1alpha1.ALMCommonObservation(definition), found
		},
		create: func(ctx context.Context, settings integration.ALMSettingsClient, key, url, token string) (*http.Response, error) {
			return settings.CreateGitlab(ctx, &sonar.AlmSettingsCreateGitlabOptions{Key: key, URL: url, PersonalAccessToken: token})
		},
		update: func(ctx context.Context, settings integration.ALMSettingsClient, key, newKey, url, token string) (*http.Response, error) {
			return settings.UpdateGitlab(ctx, &sonar.AlmSettingsUpdateGitlabOptions{Key: key, NewKey: newKey, URL: url, PersonalAccessToken: token})
		},
	}.kind()
}

// bitbucketCloud returns the Bitbucket Cloud kind.
func bitbucketCloud() kind[*v1alpha1.ALMBitbucketCloud] {
	return kind[*v1alpha1.ALMBitbucketCloud]{
		gvk:    v1alpha1.ALMBitbucketCloudGroupVersionKind,
		object: &v1alpha1.ALMBitbucketCloud{},
		list:   &v1alpha1.ALMBitbucketCloudList{},
		key:    func(setting *v1alpha1.ALMBitbucketCloud) string { return setting.Spec.ForProvider.Key },
		credentials: func(setting *v1alpha1.ALMBitbucketCloud) []credential {
			return []credential{
				{label: clientSecretLabel, connectionKey: clientSecretKey, ref: setting.Spec.ForProvider.ClientSecretRef},
			}
		},
		observe: func(setting *v1alpha1.ALMBitbucketCloud, definitions *sonar.AlmSettingsListDefinitions, key string) (found, upToDate bool) {
			definition, found := find(definitions.BitbucketCloud, key, func(definition sonar.BitbucketCloudDefinition) string { return definition.Key })
			if !found {
				return false, false
			}

			setting.Status.AtProvider = v1alpha1.ALMBitbucketCloudObservation{
				Key:       definition.Key,
				ClientID:  definition.ClientID,
				Workspace: definition.Workspace,
			}
			spec := setting.Spec.ForProvider

			return true, spec.Key == definition.Key &&
				spec.ClientID == definition.ClientID &&
				spec.Workspace == definition.Workspace
		},
		create: func(ctx context.Context, settings integration.ALMSettingsClient, setting *v1alpha1.ALMBitbucketCloud, values credentialValues) (*http.Response, error) {
			return settings.CreateBitbucketCloud(ctx, &sonar.AlmSettingsCreateBitbucketCloudOptions{
				Key:          setting.Spec.ForProvider.Key,
				ClientID:     setting.Spec.ForProvider.ClientID,
				ClientSecret: values[clientSecretKey],
				Workspace:    setting.Spec.ForProvider.Workspace,
			})
		},
		update: func(ctx context.Context, settings integration.ALMSettingsClient, setting *v1alpha1.ALMBitbucketCloud, key, newKey string, values credentialValues) (*http.Response, error) {
			return settings.UpdateBitbucketCloud(ctx, &sonar.AlmSettingsUpdateBitbucketCloudOptions{
				Key:          key,
				NewKey:       newKey,
				ClientID:     setting.Spec.ForProvider.ClientID,
				ClientSecret: values[clientSecretKey],
				Workspace:    setting.Spec.ForProvider.Workspace,
			})
		},
	}
}

// gitHub returns the GitHub kind.
func gitHub() kind[*v1alpha1.ALMGitHub] {
	return kind[*v1alpha1.ALMGitHub]{
		gvk:    v1alpha1.ALMGitHubGroupVersionKind,
		object: &v1alpha1.ALMGitHub{},
		list:   &v1alpha1.ALMGitHubList{},
		key:    func(setting *v1alpha1.ALMGitHub) string { return setting.Spec.ForProvider.Key },
		credentials: func(setting *v1alpha1.ALMGitHub) []credential {
			return []credential{
				{label: clientSecretLabel, connectionKey: clientSecretKey, ref: setting.Spec.ForProvider.ClientSecretRef},
				{label: "private key", connectionKey: privateKeyKey, ref: setting.Spec.ForProvider.PrivateKeyRef},
				{label: "webhook secret", connectionKey: webhookSecretKey, ref: setting.Spec.ForProvider.WebhookSecretRef, optional: true},
			}
		},
		observe: func(setting *v1alpha1.ALMGitHub, definitions *sonar.AlmSettingsListDefinitions, key string) (found, upToDate bool) {
			definition, found := find(definitions.Github, key, func(definition sonar.GithubDefinition) string { return definition.Key })
			if !found {
				return false, false
			}

			setting.Status.AtProvider = v1alpha1.ALMGitHubObservation{
				ALMCommonObservation: v1alpha1.ALMCommonObservation{Key: definition.Key, URL: definition.URL},
				AppID:                definition.AppID,
				ClientID:             definition.ClientID,
			}
			spec := setting.Spec.ForProvider

			return true, spec.Key == definition.Key &&
				spec.URL == definition.URL &&
				spec.AppID == definition.AppID &&
				spec.ClientID == definition.ClientID
		},
		create: func(ctx context.Context, settings integration.ALMSettingsClient, setting *v1alpha1.ALMGitHub, values credentialValues) (*http.Response, error) {
			return settings.CreateGithub(ctx, &sonar.AlmSettingsCreateGithubOptions{
				Key:           setting.Spec.ForProvider.Key,
				URL:           setting.Spec.ForProvider.URL,
				AppID:         setting.Spec.ForProvider.AppID,
				ClientID:      setting.Spec.ForProvider.ClientID,
				ClientSecret:  values[clientSecretKey],
				PrivateKey:    values[privateKeyKey],
				WebhookSecret: values[webhookSecretKey],
			})
		},
		update: func(ctx context.Context, settings integration.ALMSettingsClient, setting *v1alpha1.ALMGitHub, key, newKey string, values credentialValues) (*http.Response, error) {
			return settings.UpdateGithub(ctx, &sonar.AlmSettingsUpdateGithubOptions{
				Key:           key,
				NewKey:        newKey,
				URL:           setting.Spec.ForProvider.URL,
				AppID:         setting.Spec.ForProvider.AppID,
				ClientID:      setting.Spec.ForProvider.ClientID,
				ClientSecret:  values[clientSecretKey],
				PrivateKey:    values[privateKeyKey],
				WebhookSecret: values[webhookSecretKey],
			})
		},
	}
}
