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
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"

	"github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
)

// TestKinds tests the controller of every ALM kind.
func TestKinds(t *testing.T) {
	t.Parallel()

	azureFixture().run(t)
	bitbucketFixture().run(t)
	bitbucketCloudFixture().run(t)
	gitHubFixture().run(t)
	gitLabFixture().run(t)
}

// tokenParameters returns the spec shared by the kinds that authenticate with
// a personal access token.
func tokenParameters() v1alpha1.ALMCommonParameters {
	return v1alpha1.ALMCommonParameters{Key: testKey, URL: testURL, PersonalAccessTokenSecretRef: ref(tokenKey)}
}

// azureFixture returns the ALMAzure fixture.
func azureFixture() fixture[*v1alpha1.ALMAzure] {
	return fixture[*v1alpha1.ALMAzure]{
		kind: azure(),
		newResource: func() *v1alpha1.ALMAzure {
			return &v1alpha1.ALMAzure{
				ObjectMeta: objectMeta(),
				Spec:       v1alpha1.ALMAzureSpec{ForProvider: v1alpha1.ALMAzureParameters{ALMCommonParameters: tokenParameters()}},
			}
		},
		refs: func(mg *v1alpha1.ALMAzure) map[string]**xpv1.LocalSecretKeySelector {
			return map[string]**xpv1.LocalSecretKeySelector{"token": &mg.Spec.ForProvider.PersonalAccessTokenSecretRef}
		},
		setKey: func(mg *v1alpha1.ALMAzure, key string) { mg.Spec.ForProvider.Key = key },
		status: func(mg *v1alpha1.ALMAzure) any { return mg.Status.AtProvider },
		definitions: sonar.AlmSettingsListDefinitions{Azure: []sonar.AzureDefinition{
			{Key: "other", URL: "https://other.example.com"},
			{Key: testKey, URL: testURL},
		}},
		drifted: map[string]sonar.AlmSettingsListDefinitions{
			"URL": {Azure: []sonar.AzureDefinition{{Key: testKey, URL: "https://old.example.com"}}},
		},
		wantStatus: v1alpha1.ALMAzureObservation{ALMCommonObservation: v1alpha1.ALMCommonObservation{Key: testKey, URL: testURL}},
		wantCreate: &sonar.AlmSettingsCreateAzureOptions{Key: testKey, URL: testURL, PersonalAccessToken: secretValue("token")},
		wantUpdate: func(newKey string) any {
			return &sonar.AlmSettingsUpdateAzureOptions{Key: testKey, NewKey: newKey, URL: testURL, PersonalAccessToken: secretValue("token")}
		},
	}
}

// bitbucketFixture returns the ALMBitbucket fixture.
func bitbucketFixture() fixture[*v1alpha1.ALMBitbucket] {
	return fixture[*v1alpha1.ALMBitbucket]{
		kind: bitbucket(),
		newResource: func() *v1alpha1.ALMBitbucket {
			return &v1alpha1.ALMBitbucket{
				ObjectMeta: objectMeta(),
				Spec:       v1alpha1.ALMBitbucketSpec{ForProvider: v1alpha1.ALMBitbucketParameters{ALMCommonParameters: tokenParameters()}},
			}
		},
		refs: func(mg *v1alpha1.ALMBitbucket) map[string]**xpv1.LocalSecretKeySelector {
			return map[string]**xpv1.LocalSecretKeySelector{"token": &mg.Spec.ForProvider.PersonalAccessTokenSecretRef}
		},
		setKey: func(mg *v1alpha1.ALMBitbucket, key string) { mg.Spec.ForProvider.Key = key },
		status: func(mg *v1alpha1.ALMBitbucket) any { return mg.Status.AtProvider },
		definitions: sonar.AlmSettingsListDefinitions{Bitbucket: []sonar.BitbucketDefinition{
			{Key: "other", URL: "https://other.example.com"},
			{Key: testKey, URL: testURL},
		}},
		drifted: map[string]sonar.AlmSettingsListDefinitions{
			"URL": {Bitbucket: []sonar.BitbucketDefinition{{Key: testKey, URL: "https://old.example.com"}}},
		},
		wantStatus: v1alpha1.ALMBitbucketObservation{ALMCommonObservation: v1alpha1.ALMCommonObservation{Key: testKey, URL: testURL}},
		wantCreate: &sonar.AlmSettingsCreateBitbucketOptions{Key: testKey, URL: testURL, PersonalAccessToken: secretValue("token")},
		wantUpdate: func(newKey string) any {
			return &sonar.AlmSettingsUpdateBitbucketOptions{Key: testKey, NewKey: newKey, URL: testURL, PersonalAccessToken: secretValue("token")}
		},
	}
}

// gitLabFixture returns the ALMGitLab fixture.
func gitLabFixture() fixture[*v1alpha1.ALMGitLab] {
	return fixture[*v1alpha1.ALMGitLab]{
		kind: gitLab(),
		newResource: func() *v1alpha1.ALMGitLab {
			return &v1alpha1.ALMGitLab{
				ObjectMeta: objectMeta(),
				Spec:       v1alpha1.ALMGitLabSpec{ForProvider: v1alpha1.ALMGitLabParameters{ALMCommonParameters: tokenParameters()}},
			}
		},
		refs: func(mg *v1alpha1.ALMGitLab) map[string]**xpv1.LocalSecretKeySelector {
			return map[string]**xpv1.LocalSecretKeySelector{"token": &mg.Spec.ForProvider.PersonalAccessTokenSecretRef}
		},
		setKey: func(mg *v1alpha1.ALMGitLab, key string) { mg.Spec.ForProvider.Key = key },
		status: func(mg *v1alpha1.ALMGitLab) any { return mg.Status.AtProvider },
		definitions: sonar.AlmSettingsListDefinitions{Gitlab: []sonar.GitlabDefinition{
			{Key: "other", URL: "https://other.example.com"},
			{Key: testKey, URL: testURL},
		}},
		drifted: map[string]sonar.AlmSettingsListDefinitions{
			"URL": {Gitlab: []sonar.GitlabDefinition{{Key: testKey, URL: "https://old.example.com"}}},
		},
		wantStatus: v1alpha1.ALMGitLabObservation{ALMCommonObservation: v1alpha1.ALMCommonObservation{Key: testKey, URL: testURL}},
		wantCreate: &sonar.AlmSettingsCreateGitlabOptions{Key: testKey, URL: testURL, PersonalAccessToken: secretValue("token")},
		wantUpdate: func(newKey string) any {
			return &sonar.AlmSettingsUpdateGitlabOptions{Key: testKey, NewKey: newKey, URL: testURL, PersonalAccessToken: secretValue("token")}
		},
	}
}

// bitbucketCloudFixture returns the ALMBitbucketCloud fixture.
func bitbucketCloudFixture() fixture[*v1alpha1.ALMBitbucketCloud] {
	return fixture[*v1alpha1.ALMBitbucketCloud]{
		kind: bitbucketCloud(),
		newResource: func() *v1alpha1.ALMBitbucketCloud {
			return &v1alpha1.ALMBitbucketCloud{
				ObjectMeta: objectMeta(),
				Spec: v1alpha1.ALMBitbucketCloudSpec{ForProvider: v1alpha1.ALMBitbucketCloudParameters{
					Key:             testKey,
					ClientID:        testClientID,
					ClientSecretRef: ref(clientSecretKey),
					Workspace:       testWorkspace,
				}},
			}
		},
		refs: func(mg *v1alpha1.ALMBitbucketCloud) map[string]**xpv1.LocalSecretKeySelector {
			return map[string]**xpv1.LocalSecretKeySelector{"clientSecret": &mg.Spec.ForProvider.ClientSecretRef}
		},
		setKey: func(mg *v1alpha1.ALMBitbucketCloud, key string) { mg.Spec.ForProvider.Key = key },
		status: func(mg *v1alpha1.ALMBitbucketCloud) any { return mg.Status.AtProvider },
		definitions: sonar.AlmSettingsListDefinitions{BitbucketCloud: []sonar.BitbucketCloudDefinition{
			{Key: "other", ClientID: "other", Workspace: "other"},
			{Key: testKey, ClientID: testClientID, Workspace: testWorkspace},
		}},
		drifted: map[string]sonar.AlmSettingsListDefinitions{
			"ClientID":  {BitbucketCloud: []sonar.BitbucketCloudDefinition{{Key: testKey, ClientID: "old", Workspace: testWorkspace}}},
			"Workspace": {BitbucketCloud: []sonar.BitbucketCloudDefinition{{Key: testKey, ClientID: testClientID, Workspace: "old"}}},
		},
		wantStatus: v1alpha1.ALMBitbucketCloudObservation{Key: testKey, ClientID: testClientID, Workspace: testWorkspace},
		wantCreate: &sonar.AlmSettingsCreateBitbucketCloudOptions{
			Key: testKey, ClientID: testClientID, ClientSecret: secretValue("clientSecret"), Workspace: testWorkspace,
		},
		wantUpdate: func(newKey string) any {
			return &sonar.AlmSettingsUpdateBitbucketCloudOptions{
				Key: testKey, NewKey: newKey, ClientID: testClientID, ClientSecret: secretValue("clientSecret"), Workspace: testWorkspace,
			}
		},
	}
}

// gitHubFixture returns the ALMGitHub fixture, with a webhook secret.
func gitHubFixture() fixture[*v1alpha1.ALMGitHub] {
	return fixture[*v1alpha1.ALMGitHub]{
		kind: gitHub(),
		newResource: func() *v1alpha1.ALMGitHub {
			return &v1alpha1.ALMGitHub{
				ObjectMeta: objectMeta(),
				Spec: v1alpha1.ALMGitHubSpec{ForProvider: v1alpha1.ALMGitHubParameters{
					Key:              testKey,
					URL:              testURL,
					AppID:            testAppID,
					ClientID:         testClientID,
					ClientSecretRef:  ref(clientSecretKey),
					PrivateKeyRef:    ref(privateKeyKey),
					WebhookSecretRef: ref(webhookSecretKey),
				}},
			}
		},
		refs: func(mg *v1alpha1.ALMGitHub) map[string]**xpv1.LocalSecretKeySelector {
			return map[string]**xpv1.LocalSecretKeySelector{
				"clientSecret":  &mg.Spec.ForProvider.ClientSecretRef,
				"privateKey":    &mg.Spec.ForProvider.PrivateKeyRef,
				"webhookSecret": &mg.Spec.ForProvider.WebhookSecretRef,
			}
		},
		setKey: func(mg *v1alpha1.ALMGitHub, key string) { mg.Spec.ForProvider.Key = key },
		status: func(mg *v1alpha1.ALMGitHub) any { return mg.Status.AtProvider },
		definitions: sonar.AlmSettingsListDefinitions{Github: []sonar.GithubDefinition{
			{Key: "other", URL: "https://other.example.com", AppID: "other", ClientID: "other"},
			{Key: testKey, URL: testURL, AppID: testAppID, ClientID: testClientID},
		}},
		drifted: map[string]sonar.AlmSettingsListDefinitions{
			"URL":      {Github: []sonar.GithubDefinition{{Key: testKey, URL: "https://old.example.com", AppID: testAppID, ClientID: testClientID}}},
			"AppID":    {Github: []sonar.GithubDefinition{{Key: testKey, URL: testURL, AppID: "old", ClientID: testClientID}}},
			"ClientID": {Github: []sonar.GithubDefinition{{Key: testKey, URL: testURL, AppID: testAppID, ClientID: "old"}}},
		},
		wantStatus: v1alpha1.ALMGitHubObservation{
			ALMCommonObservation: v1alpha1.ALMCommonObservation{Key: testKey, URL: testURL},
			AppID:                testAppID,
			ClientID:             testClientID,
		},
		wantCreate: &sonar.AlmSettingsCreateGithubOptions{
			Key: testKey, URL: testURL, AppID: testAppID, ClientID: testClientID,
			ClientSecret: secretValue("clientSecret"), PrivateKey: secretValue("privateKey"), WebhookSecret: secretValue("webhookSecret"),
		},
		wantUpdate: func(newKey string) any {
			return &sonar.AlmSettingsUpdateGithubOptions{
				Key: testKey, NewKey: newKey, URL: testURL, AppID: testAppID, ClientID: testClientID,
				ClientSecret: secretValue("clientSecret"), PrivateKey: secretValue("privateKey"), WebhookSecret: secretValue("webhookSecret"),
			}
		},
	}
}

// TestGitHubWithoutWebhookSecret tests that the webhook secret is optional: it
// is sent and saved empty, and does not make the resource out of date.
func TestGitHubWithoutWebhookSecret(t *testing.T) {
	t.Parallel()

	var written []any

	fixture := gitHubFixture()
	saved := map[string][]byte{"clientSecret": []byte(secretValue("clientSecret")), "privateKey": []byte(secretValue("privateKey"))}
	kube := newKube(t).WithObjects(secret(credentialsSecret, saved), secret(connectionSecret, saved)).Build()
	e := fixture.external(kube, settingsClient(&fixture.definitions, func(options any) error {
		written = append(written, options)

		return nil
	}))

	mg := fixture.existing()
	mg.Spec.ForProvider.WebhookSecretRef = nil

	observation, err := e.Observe(context.Background(), mg)
	checkError(t, err, "")

	if !observation.ResourceUpToDate {
		t.Error("Observe() reported the resource out of date")
	}

	creation, err := e.Create(context.Background(), mg)
	checkError(t, err, "")

	wantDetails := managed.ConnectionDetails{"clientSecret": saved["clientSecret"], "privateKey": saved["privateKey"], "webhookSecret": []byte{}}
	if diff := cmp.Diff(wantDetails, creation.ConnectionDetails); diff != "" {
		t.Errorf("Create() connection details mismatch (-want +got):\n%s", diff)
	}

	want := []any{&sonar.AlmSettingsCreateGithubOptions{
		Key: testKey, URL: testURL, AppID: testAppID, ClientID: testClientID,
		ClientSecret: secretValue("clientSecret"), PrivateKey: secretValue("privateKey"),
	}}
	if diff := cmp.Diff(want, written); diff != "" {
		t.Errorf("Create() options mismatch (-want +got):\n%s", diff)
	}
}
