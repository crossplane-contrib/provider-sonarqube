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

// Package controllertest provides helpers to test the controllers built with
// the generic package.
package controllertest

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	fakekube "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	"github.com/crossplane/provider-sonarqube/apis"
	apisv1alpha1 "github.com/crossplane/provider-sonarqube/apis/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// namespace contains every object of the tests.
	namespace = "default"
	// providerConfigKind is the kind of the ProviderConfig references.
	providerConfigKind = "ProviderConfig"
	// providerConfigName is the name of the existing ProviderConfig.
	providerConfigName = "config"
	// secretName is the name of the secret of the ProviderConfig.
	secretName = "credentials"
	// secretKey is the key of the token in the secret.
	secretKey = "token"
)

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
	return errors.New("runnable rejected")
}

// newManager returns a manager that is never started, so it needs no API
// server. It accepts several controllers with the same name.
func newManager(t *testing.T) ctrl.Manager {
	t.Helper()

	mgr, err := ctrl.NewManager(&rest.Config{Host: "http://127.0.0.1:0"}, ctrl.Options{
		Scheme:     Scheme(t),
		Controller: config.Controller{SkipNameValidation: new(true)},
	})
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}

	return mgr
}

// Scheme returns a scheme with the core types and the types of the provider.
func Scheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()

	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, apis.AddToScheme} {
		err := add(scheme)
		if err != nil {
			t.Fatalf("AddToScheme() error = %v", err)
		}
	}

	return scheme
}

// Response returns an HTTP response with an empty body.
func Response(statusCode int) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)),
		Body:       http.NoBody,
	}
}

// EquateErrorMessages returns an option that compares errors by message.
func EquateErrorMessages() cmp.Option {
	return cmp.Comparer(func(x, y error) bool {
		if x == nil || y == nil {
			return x == nil && y == nil
		}

		return x.Error() == y.Error()
	})
}

// CheckError reports a test error unless err contains want, or is nil when
// want is empty.
func CheckError(t *testing.T, method, want string, err error) {
	t.Helper()

	switch {
	case want == "" && err != nil:
		t.Errorf("%s() unexpected error: %v", method, err)
	case want != "" && err == nil:
		t.Errorf("%s() expected error containing %q, got nil", method, want)
	case want != "" && !strings.Contains(err.Error(), want):
		t.Errorf("%s() error = %q, want substring %q", method, err.Error(), want)
	}
}

// CheckSameError reports a test error unless err is nil when want is nil, or
// has the message of want.
func CheckSameError(t *testing.T, method string, want, err error) {
	t.Helper()

	if (want == nil) != (err == nil) || (want != nil && want.Error() != err.Error()) {
		t.Errorf("%s() error = %v, want %v", method, err, want)
	}
}

// CheckDiff reports a test error describing the differences between want and
// got, if any. subject names the compared values.
func CheckDiff(t *testing.T, subject string, want, got any) {
	t.Helper()

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("%s mismatch (-want +got):\n%s", subject, diff)
	}
}

// WithExternalName sets the external name of object and returns it.
func WithExternalName[T metav1.Object](name string, object T) T {
	meta.SetExternalName(object, name)

	return object
}

// Run tests the setup and the connector of a controller whose external client
// is an E.
func Run[E any, T resource.ModernManaged](t *testing.T, described generic.Controller[T], setupGated func(ctrl.Manager, helpers.Options) error) {
	t.Helper()

	t.Run("Kinds", func(t *testing.T) {
		t.Parallel()

		scheme := Scheme(t)
		checkKind(t, scheme, described.Object, described.GVK)
		checkKind(t, scheme, described.List, described.GVK.GroupVersion().WithKind(described.GVK.Kind+"List"))
	})

	t.Run("Setup", func(t *testing.T) {
		t.Parallel()

		err := described.Setup(newManager(t), helpers.Options{Options: controller.DefaultOptions()})
		CheckError(t, "Setup", "", err)
	})

	t.Run("SetupGated", func(t *testing.T) {
		t.Parallel()
		testSetupGated(t, described.GVK, setupGated)
	})

	t.Run("Connect", func(t *testing.T) {
		t.Parallel()
		testConnect[E](t, described)
	})
}

// checkKind tests that scheme maps object to want.
func checkKind(t *testing.T, scheme *runtime.Scheme, object runtime.Object, want schema.GroupVersionKind) {
	t.Helper()

	got, err := apiutil.GVKForObject(object, scheme)
	if err != nil {
		t.Fatalf("GVKForObject() error = %v", err)
	}

	if got != want {
		t.Errorf("%T is a %v, want %v", object, got, want)
	}
}

// testSetupGated tests that the setup only waits for gvk, and that the
// callback panics with the kind when the setup fails.
func testSetupGated(t *testing.T, gvk schema.GroupVersionKind, setupGated func(ctrl.Manager, helpers.Options) error) {
	t.Helper()

	registered := gate{}
	options := helpers.Options{Options: controller.DefaultOptions()}
	options.Gate = registered

	err := setupGated(failingManager{Manager: newManager(t)}, options)
	if err != nil {
		t.Fatalf("SetupGated() error = %v", err)
	}

	callback, found := registered[gvk]
	if !found || len(registered) != 1 {
		t.Fatalf("SetupGated() registered %d kinds, want only %v", len(registered), gvk)
	}

	defer func() {
		err, ok := recover().(error)
		if !ok || !strings.HasPrefix(err.Error(), "cannot setup "+gvk.Kind+" controller: ") {
			t.Errorf("callback panicked with %v, want a setup error", err)
		}
	}()

	callback()
}

// testConnect tests connecting without, with a missing and with a valid
// ProviderConfig, and disconnecting.
func testConnect[E any, T resource.ModernManaged](t *testing.T, described generic.Controller[T]) {
	t.Helper()

	cases := map[string]struct {
		ref     *xpv1.ProviderConfigReference
		wantErr string
	}{
		"TrackUsageError": {wantErr: generic.ErrTrackPCUsage},
		"GetConfigError":  {ref: &xpv1.ProviderConfigReference{Kind: providerConfigKind, Name: "absent"}, wantErr: generic.ErrGetPC},
		"Success":         {ref: &xpv1.ProviderConfigReference{Kind: providerConfigKind, Name: providerConfigName}},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			managedResource, ok := described.Object.DeepCopyObject().(T)
			if !ok {
				t.Fatalf("Object is a %T, want a managed resource", described.Object)
			}

			managedResource.SetName("resource")
			managedResource.SetNamespace(namespace)
			managedResource.SetUID("uid")
			managedResource.SetProviderConfigReference(testCase.ref)

			kube := fakekube.NewClientBuilder().WithScheme(Scheme(t)).WithObjects(newSecret(), newProviderConfig()).Build()

			got, err := described.Connector(kube).Connect(context.Background(), managedResource)
			CheckError(t, "Connect", testCase.wantErr, err)

			if testCase.wantErr != "" {
				if got != nil {
					t.Errorf("Connect() = %T, want nil", got)
				}

				return
			}

			checkClient[E](t, got)
		})
	}
}

// checkClient tests that client is an E that disconnects without error.
func checkClient[E any, T resource.Managed](t *testing.T, client managed.TypedExternalClient[T]) {
	t.Helper()

	if _, ok := any(client).(E); !ok {
		t.Fatalf("Connect() = %T, want %T", client, *new(E))
	}

	err := client.Disconnect(context.Background())
	CheckError(t, "Disconnect", "", err)
}

// newSecret returns the secret read by newProviderConfig.
func newSecret() *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: namespace},
		Data:       map[string][]byte{secretKey: []byte("provider-token")},
	}
}

// newProviderConfig returns a ProviderConfig authenticating with a token.
func newProviderConfig() *apisv1alpha1.ProviderConfig {
	return &apisv1alpha1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: providerConfigName, Namespace: namespace},
		Spec: apisv1alpha1.ProviderConfigSpec{
			BaseURL: "http://localhost:9000",
			Token: &apisv1alpha1.ProviderCredentials{
				Source: xpv1.CredentialsSourceSecret,
				CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
					SecretRef: &xpv1.SecretKeySelector{
						SecretReference: xpv1.SecretReference{Name: secretName, Namespace: namespace},
						Key:             secretKey,
					},
				},
			},
		},
	}
}
