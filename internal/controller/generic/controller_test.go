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

package generic

import (
	"context"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	fakekube "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	apisv1alpha1 "github.com/crossplane/provider-sonarqube/apis/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// external is an external client recording how it was constructed.
type external struct {
	managed.TypedExternalClient[*v1alpha1.Webhook]
	NopDisconnecter

	kube   client.Client
	config common.Config
}

// Disconnect calls the Disconnect method under test.
func (e *external) Disconnect(ctx context.Context) error {
	return e.NopDisconnecter.Disconnect(ctx)
}

// newController returns a controller of Webhook resources.
func newController() Controller[*v1alpha1.Webhook] {
	return Controller[*v1alpha1.Webhook]{
		GVK:    v1alpha1.WebhookGroupVersionKind,
		Object: &v1alpha1.Webhook{},
		List:   &v1alpha1.WebhookList{},
		NewExternal: func(kube client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.Webhook] {
			return &external{kube: kube, config: config}
		},
	}
}

// newScheme returns a scheme with the types used by the controller.
func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()

	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, apisv1alpha1.SchemeBuilder.AddToScheme, v1alpha1.SchemeBuilder.AddToScheme} {
		err := add(scheme)
		if err != nil {
			t.Fatalf("AddToScheme() error = %v", err)
		}
	}

	return scheme
}

// newManager returns a manager that is never started, so it needs no API
// server.
func newManager(t *testing.T) ctrl.Manager {
	t.Helper()

	mgr, err := ctrl.NewManager(&rest.Config{Host: "http://127.0.0.1:0"}, ctrl.Options{Scheme: newScheme(t)})
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}

	return mgr
}

// gate records the callbacks registered by GVK.
type gate map[schema.GroupVersionKind]func()

// Register records the callback of every GVK.
func (g gate) Register(callback func(), gvks ...schema.GroupVersionKind) {
	for _, gvk := range gvks {
		g[gvk] = callback
	}
}

// Set does nothing.
func (gate) Set(schema.GroupVersionKind, bool) bool {
	return false
}

// failingManager is a manager that rejects every runnable.
type failingManager struct {
	ctrl.Manager
}

// Add returns an error.
func (failingManager) Add(manager.Runnable) error {
	return errors.New("boom")
}

// TestSetupGated tests that the setup waits for the gate, and that the
// callback panics with the kind when the setup fails.
func TestSetupGated(t *testing.T) {
	t.Parallel()

	registered := gate{}
	options := helpers.Options{Options: controller.DefaultOptions()}
	options.Gate = registered
	options.MetricOptions = &controller.MetricOptions{MRStateMetrics: statemetrics.NewMRStateMetrics()}

	err := newController().SetupGated(failingManager{Manager: newManager(t)}, options)
	if err != nil {
		t.Fatalf("SetupGated() error = %v", err)
	}

	callback, found := registered[v1alpha1.WebhookGroupVersionKind]
	if !found || len(registered) != 1 {
		t.Fatalf("SetupGated() registered %v, want only %v", registered, v1alpha1.WebhookGroupVersionKind)
	}

	defer func() {
		err, ok := recover().(error)
		if !ok || !strings.HasPrefix(err.Error(), "cannot setup Webhook controller: ") {
			t.Errorf("callback panicked with %v, want a setup error", err)
		}
	}()

	callback()
}

// TestSetup tests that the controller is added to the manager under the name
// derived from its group and kind, with its own reconciler options.
func TestSetup(t *testing.T) {
	t.Parallel()

	mgr := newManager(t)
	options := helpers.Options{Options: controller.DefaultOptions()}
	applied := 0

	described := newController()
	described.Options = func(kube client.Client) []managed.ReconcilerOption {
		if kube == nil {
			t.Error("Options() received no client")
		}

		return []managed.ReconcilerOption{func(*managed.Reconciler) { applied++ }}
	}

	err := described.Setup(mgr, options)
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}

	if applied != 1 {
		t.Errorf("Setup() applied the specific options %d times, want 1", applied)
	}

	// Controller names are unique, so the second setup reports the name.
	name := managed.ControllerName(v1alpha1.WebhookGroupKind)

	err = newController().Setup(mgr, options)
	if err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("second Setup() error = %v, want to contain %q", err, name)
	}
}

// TestConnect tests connecting with missing and valid ProviderConfigs.
func TestConnect(t *testing.T) {
	t.Parallel()

	const namespace = "default"

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "credentials", Namespace: namespace},
		Data:       map[string][]byte{"token": []byte("provider-token")},
	}
	providerConfig := &apisv1alpha1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "config", Namespace: namespace},
		Spec: apisv1alpha1.ProviderConfigSpec{
			BaseURL: "http://localhost:9000",
			Token: &apisv1alpha1.ProviderCredentials{
				Source: xpv1.CredentialsSourceSecret,
				CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
					SecretRef: &xpv1.SecretKeySelector{SecretReference: xpv1.SecretReference{Name: secret.Name, Namespace: namespace}, Key: "token"},
				},
			},
		},
	}

	cases := map[string]struct {
		ref        *xpv1.ProviderConfigReference
		wantErr    string
		wantUsages int
	}{
		"NoReference":           {wantErr: ErrTrackPCUsage},
		"MissingProviderConfig": {ref: &xpv1.ProviderConfigReference{Kind: "ProviderConfig", Name: "absent"}, wantErr: ErrGetPC, wantUsages: 1},
		"Success":               {ref: &xpv1.ProviderConfigReference{Kind: "ProviderConfig", Name: "config"}, wantUsages: 1},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := fakekube.NewClientBuilder().WithScheme(newScheme(t)).WithObjects(secret.DeepCopy(), providerConfig.DeepCopy()).Build()
			webhook := &v1alpha1.Webhook{ObjectMeta: metav1.ObjectMeta{Name: "webhook", Namespace: namespace, UID: "uid"}}
			webhook.SetProviderConfigReference(tc.ref)

			got, err := newController().Connector(kube).Connect(context.Background(), webhook)

			usages := &apisv1alpha1.ProviderConfigUsageList{}

			listErr := kube.List(context.Background(), usages)
			if listErr != nil {
				t.Fatalf("List() error = %v", listErr)
			}

			if diff := cmp.Diff(tc.wantUsages, len(usages.Items)); diff != "" {
				t.Errorf("ProviderConfigUsages (-want +got):\n%s", diff)
			}

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || got != nil {
					t.Errorf("Connect() = %v, %v, want error %q", got, err, tc.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Connect() error = %v", err)
			}

			ext, ok := got.(*external)
			if !ok || ext.kube == nil || ext.config.BaseURL != providerConfig.Spec.BaseURL {
				t.Fatalf("Connect() = %#v, want a client using the ProviderConfig", got)
			}

			err = ext.Disconnect(context.Background())
			if err != nil {
				t.Errorf("Disconnect() error = %v", err)
			}
		})
	}
}
