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

package webhook

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	fakekube "sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

const (
	// testExternalName is the external name used in tests.
	testExternalName = "webhook-key-abc123"
	// testWebhookName is the webhook display name used in tests.
	testWebhookName = "my-webhook"
	// testWebhookURL is the webhook target URL used in tests.
	testWebhookURL = "https://ci.example.com/hook"
	// testSecretValue is the HMAC secret value used in tests.
	testSecretValue = "supersecrethmacvalue123"
)

// webhookSecretRef creates a test LocalSecretKeySelector.
func webhookSecretRef(name, key string) *xpv1.LocalSecretKeySelector {
	return &xpv1.LocalSecretKeySelector{
		LocalSecretReference: xpv1.LocalSecretReference{Name: name},
		Key:                  key,
	}
}

// testKubeSecret creates a Kubernetes Secret with a single key-value pair.
func testKubeSecret(name, namespace, key, value string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Data:       map[string][]byte{key: []byte(value)},
	}
}

// newTestWebhook creates a Webhook resource for use in tests.
func newTestWebhook(externalName string, secretKeyRef *xpv1.LocalSecretKeySelector) *v1alpha1.Webhook {
	webhookResource := &v1alpha1.Webhook{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test-webhook",
			Namespace:   "default",
			Annotations: map[string]string{},
			UID:         types.UID("webhook-uid"),
		},
		Spec: v1alpha1.WebhookSpec{
			ManagedResourceSpec: xpv1.ManagedResourceSpec{},
			ForProvider: v1alpha1.WebhookParameters{
				Name:      testWebhookName,
				URL:       testWebhookURL,
				SecretRef: secretKeyRef,
			},
		},
	}

	if externalName != "" {
		meta.SetExternalName(webhookResource, externalName)
	}

	return webhookResource
}

// buildKubeClient creates a fake Kubernetes client with the given objects.
func buildKubeClient(objects []runtime.Object) *fakekube.ClientBuilder {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)

	builder := fakekube.NewClientBuilder().WithScheme(scheme)
	builder = builder.WithRuntimeObjects(objects...)

	return builder
}

// TestObserve tests observing Webhook resource state.
func TestObserve(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Webhook
	}

	type want struct {
		observation managed.ExternalObservation
		errSubstr   string
	}

	cases := map[string]struct {
		objects       []runtime.Object
		webhookClient *fake.MockWebhooksClient
		args          args
		want          want
	}{
		"MissingExternalNameReturnsNotExists": {
			objects:       []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{},
			args:          args{ctx: context.Background(), mg: newTestWebhook("", nil)},
			want:          want{observation: managed.ExternalObservation{ResourceExists: false}},
		},
		"ListErrorReturnsError": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return nil, controllertest.Response(http.StatusInternalServerError), errors.New("api error")
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{observation: managed.ExternalObservation{}, errSubstr: errListWebhooks},
		},
		"WebhookNotInListReturnsNotExists": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{observation: managed.ExternalObservation{ResourceExists: false}},
		},
		"WebhookExistsAndUpToDate": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: testWebhookName, URL: testWebhookURL},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{observation: managed.ExternalObservation{
				ResourceExists: true, ResourceUpToDate: true, ConnectionDetails: managed.ConnectionDetails{},
			}},
		},
		"WebhookExistsNameChanged": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: "old-name", URL: testWebhookURL},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{observation: managed.ExternalObservation{
				ResourceExists: true, ResourceUpToDate: false, ConnectionDetails: managed.ConnectionDetails{},
			}},
		},
		"SecretRefSetButNoSecretOnSonar": {
			objects: []runtime.Object{testKubeSecret("hook-secret", "default", "value", testSecretValue)},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: testWebhookName, URL: testWebhookURL, HasSecret: false},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, webhookSecretRef("hook-secret", "value"))},
			want: want{observation: managed.ExternalObservation{
				ResourceExists: true, ResourceUpToDate: false, ConnectionDetails: managed.ConnectionDetails{},
			}},
		},
		"ReadSecretErrorReturnsError": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: testWebhookName, URL: testWebhookURL},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, webhookSecretRef("missing-secret", "value"))},
			want: want{observation: managed.ExternalObservation{}, errSubstr: errGetSecret},
		},
		"SavedSecretMissingTreatedAsEmpty": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: testWebhookName, URL: testWebhookURL, HasSecret: false},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: func() *v1alpha1.Webhook {
				wh := newTestWebhook(testExternalName, nil)
				wh.SetWriteConnectionSecretToReference(&xpv1.LocalSecretReference{Name: "missing-conn-secret"})

				return wh
			}()},
			want: want{observation: managed.ExternalObservation{
				ResourceExists: true, ResourceUpToDate: true, ConnectionDetails: managed.ConnectionDetails{},
			}},
		},
		"SavedSecretMatchesCurrentSecret": {
			objects: []runtime.Object{
				testKubeSecret("hook-secret", "default", "value", testSecretValue),
				testKubeSecret("conn-secret", "default", connectionDetailSecretKey, testSecretValue),
			},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: testWebhookName, URL: testWebhookURL, HasSecret: true},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: func() *v1alpha1.Webhook {
				wh := newTestWebhook(testExternalName, webhookSecretRef("hook-secret", "value"))
				wh.SetWriteConnectionSecretToReference(&xpv1.LocalSecretReference{Name: "conn-secret"})

				return wh
			}()},
			want: want{observation: managed.ExternalObservation{
				ResourceExists: true, ResourceUpToDate: true, ConnectionDetails: managed.ConnectionDetails{},
			}},
		},
		"SecretRotatedNotUpToDate": {
			objects: []runtime.Object{
				testKubeSecret("hook-secret", "default", "value", "new-secret"),
				testKubeSecret("conn-secret", "default", connectionDetailSecretKey, "old-secret"),
			},
			webhookClient: &fake.MockWebhooksClient{
				ListFn: func(_ *sonar.WebhooksListOptions) (*sonar.WebhooksList, *http.Response, error) {
					return &sonar.WebhooksList{Webhooks: []sonar.WebhooksDefinition{
						{Key: testExternalName, Name: testWebhookName, URL: testWebhookURL, HasSecret: true},
					}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: func() *v1alpha1.Webhook {
				wh := newTestWebhook(testExternalName, webhookSecretRef("hook-secret", "value"))
				wh.SetWriteConnectionSecretToReference(&xpv1.LocalSecretReference{Name: "conn-secret"})

				return wh
			}()},
			want: want{observation: managed.ExternalObservation{
				ResourceExists: true, ResourceUpToDate: false, ConnectionDetails: managed.ConnectionDetails{},
			}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := buildKubeClient(tc.objects).Build()
			externalClient := &external{kubeClient: kube, client: tc.webhookClient}

			got, err := externalClient.Observe(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Observe", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if got.ResourceExists != tc.want.observation.ResourceExists {
				t.Errorf("Observe().ResourceExists = %v, want %v", got.ResourceExists, tc.want.observation.ResourceExists)
			}

			if got.ResourceUpToDate != tc.want.observation.ResourceUpToDate {
				t.Errorf("Observe().ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want.observation.ResourceUpToDate)
			}
		})
	}
}

// TestCreate tests creating Webhook resources.
func TestCreate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Webhook
	}

	type want struct {
		errSubstr string
	}

	cases := map[string]struct {
		objects       []runtime.Object
		webhookClient *fake.MockWebhooksClient
		args          args
		want          want
	}{
		"MissingSecretReturnsError": {
			objects:       []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{},
			args:          args{ctx: context.Background(), mg: newTestWebhook("", webhookSecretRef("missing-secret", "value"))},
			want:          want{errSubstr: errGetSecret},
		},
		"CreateAPIErrorReturnsError": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				CreateFn: func(_ *sonar.WebhooksCreateOptions) (*sonar.WebhooksCreate, *http.Response, error) {
					return nil, controllertest.Response(http.StatusInternalServerError), errors.New("api error")
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook("", nil)},
			want: want{errSubstr: errCreateWebhook},
		},
		"SuccessfulCreate": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				CreateFn: func(_ *sonar.WebhooksCreateOptions) (*sonar.WebhooksCreate, *http.Response, error) {
					return &sonar.WebhooksCreate{Webhook: sonar.WebhooksDefinition{Key: testExternalName}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook("", nil)},
			want: want{},
		},
		"SuccessfulCreateWithSecret": {
			objects: []runtime.Object{testKubeSecret("hook-secret", "default", "value", testSecretValue)},
			webhookClient: &fake.MockWebhooksClient{
				CreateFn: func(opt *sonar.WebhooksCreateOptions) (*sonar.WebhooksCreate, *http.Response, error) {
					if opt.Secret != testSecretValue {
						return nil, nil, errors.Errorf("unexpected secret: got %q want %q", opt.Secret, testSecretValue)
					}

					return &sonar.WebhooksCreate{Webhook: sonar.WebhooksDefinition{Key: testExternalName}}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook("", webhookSecretRef("hook-secret", "value"))},
			want: want{},
		},
		"CreateAPIReturnsEmptyWebhookKey": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				CreateFn: func(_ *sonar.WebhooksCreateOptions) (*sonar.WebhooksCreate, *http.Response, error) {
					return &sonar.WebhooksCreate{}, controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook("", nil)},
			want: want{errSubstr: "API response missing webhook key"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := buildKubeClient(tc.objects).Build()
			externalClient := &external{kubeClient: kube, client: tc.webhookClient}

			_, err := externalClient.Create(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Create", tc.want.errSubstr, err)
		})
	}
}

// TestUpdate tests updating Webhook resources.
func TestUpdate(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Webhook
	}

	type want struct {
		errSubstr string
	}

	cases := map[string]struct {
		objects       []runtime.Object
		webhookClient *fake.MockWebhooksClient
		args          args
		want          want
	}{
		"MissingExternalNameReturnsError": {
			objects:       []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{},
			args:          args{ctx: context.Background(), mg: newTestWebhook("", nil)},
			want:          want{errSubstr: "external name is not set"},
		},
		"UpdateAPIErrorReturnsError": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				UpdateFn: func(_ *sonar.WebhooksUpdateOptions) (*http.Response, error) {
					//nolint:nilnil // Intentional: simulating partial HTTP failure.
					return controllertest.Response(http.StatusInternalServerError), errors.New("api error")
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{errSubstr: errUpdateWebhook},
		},
		"SuccessfulUpdate": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				UpdateFn: func(_ *sonar.WebhooksUpdateOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusNoContent), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{},
		},
		"UpdateReadSecretErrorReturnsError": {
			objects:       []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{},
			args:          args{ctx: context.Background(), mg: newTestWebhook(testExternalName, webhookSecretRef("missing-secret", "value"))},
			want:          want{errSubstr: errGetSecret},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := buildKubeClient(tc.objects).Build()
			externalClient := &external{kubeClient: kube, client: tc.webhookClient}

			_, err := externalClient.Update(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Update", tc.want.errSubstr, err)
		})
	}
}

// TestDelete tests deleting Webhook resources.
func TestDelete(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.Webhook
	}

	type want struct {
		errSubstr string
	}

	cases := map[string]struct {
		objects       []runtime.Object
		webhookClient *fake.MockWebhooksClient
		args          args
		want          want
	}{
		"MissingExternalNameIsNoop": {
			objects:       []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{},
			args:          args{ctx: context.Background(), mg: newTestWebhook("", nil)},
			want:          want{},
		},
		"DeleteAPIErrorReturnsError": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				DeleteFn: func(_ *sonar.WebhooksDeleteOptions) (*http.Response, error) {
					//nolint:nilnil // Intentional: simulating partial HTTP failure.
					return controllertest.Response(http.StatusInternalServerError), errors.New("api error")
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{errSubstr: errDeleteWebhook},
		},
		"SuccessfulDelete": {
			objects: []runtime.Object{},
			webhookClient: &fake.MockWebhooksClient{
				DeleteFn: func(_ *sonar.WebhooksDeleteOptions) (*http.Response, error) {
					return controllertest.Response(http.StatusNoContent), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestWebhook(testExternalName, nil)},
			want: want{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := buildKubeClient(tc.objects).Build()
			externalClient := &external{kubeClient: kube, client: tc.webhookClient}

			_, err := externalClient.Delete(tc.args.ctx, tc.args.mg)

			controllertest.CheckError(t, "Delete", tc.want.errSubstr, err)
		})
	}
}

// TestTransportErrorDoesNotLeakSecret tests that a transport failure while
// sending the webhook secret does not put the secret in the returned error,
// which crossplane-runtime publishes to conditions, events and logs.
func TestTransportErrorDoesNotLeakSecret(t *testing.T) {
	t.Parallel()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() unexpected error: %v", err)
	}

	unreachableURL := "http://" + listener.Addr().String() + "/api"
	_ = listener.Close()

	webhooksClient := integration.NewWebhooksClient(common.Config{
		AuthType: common.PersonalAccessToken,
		Token:    "dummy-token",
		BaseURL:  unreachableURL,
	})
	kube := buildKubeClient([]runtime.Object{testKubeSecret("hook-secret", "default", "value", testSecretValue)}).Build()
	externalClient := &external{kubeClient: kube, client: webhooksClient}

	_, createErr := externalClient.Create(context.Background(), newTestWebhook("", webhookSecretRef("hook-secret", "value")))
	_, updateErr := externalClient.Update(context.Background(), newTestWebhook(testExternalName, webhookSecretRef("hook-secret", "value")))

	for operation, gotErr := range map[string]error{"Create": createErr, "Update": updateErr} {
		if gotErr == nil {
			t.Fatalf("%s() expected a transport error, got nil", operation)
		}

		if strings.Contains(gotErr.Error(), testSecretValue) {
			t.Errorf("%s() error leaks the webhook secret: %q", operation, gotErr.Error())
		}
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
