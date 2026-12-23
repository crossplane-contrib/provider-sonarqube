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

package license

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
	"github.com/google/go-cmp/cmp"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	fakekube "sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	instance "github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/controller/controllertest"
	"github.com/crossplane/provider-sonarqube/internal/fake"
)

const (
	// testLicenseKey is the desired license key referenced by LicenseKeySecretRef.
	testLicenseKey = "test-license-key-abc123"
)

// secretRef builds a LocalSecretKeySelector read from the License namespace.
func secretRef(name, key string) *xpv1.LocalSecretKeySelector {
	return &xpv1.LocalSecretKeySelector{
		LocalSecretReference: xpv1.LocalSecretReference{Name: name},
		Key:                  key,
	}
}

// testSecret creates a test secret with a single key-value pair.
func testSecret(name, namespace, key, value string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Data:       map[string][]byte{key: []byte(value)},
	}
}

// newTestLicense creates a test License resource.
func newTestLicense(externalName string, licenseKeyRef *xpv1.LocalSecretKeySelector) *v1alpha1.License {
	l := &v1alpha1.License{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test-license",
			Namespace:   "default",
			Annotations: map[string]string{},
			UID:         types.UID("test-license-uid"),
		},
		Spec: v1alpha1.LicenseSpec{
			ForProvider: v1alpha1.LicenseParameters{LicenseKeySecretRef: licenseKeyRef},
		},
	}
	if externalName != "" {
		meta.SetExternalName(l, externalName)
	}

	return l
}

// newTestLicenseWithEndpoint creates a test License resource sourcing its
// license key from endpoint.
func newTestLicenseWithEndpoint(externalName string, endpoint *v1alpha1.LicenseEndpoint) *v1alpha1.License {
	l := &v1alpha1.License{
		ObjectMeta: metav1.ObjectMeta{
			Name:        "test-license",
			Namespace:   "default",
			Annotations: map[string]string{},
			UID:         types.UID("test-license-uid"),
		},
		Spec: v1alpha1.LicenseSpec{
			ForProvider: v1alpha1.LicenseParameters{Endpoint: endpoint},
		},
	}
	if externalName != "" {
		meta.SetExternalName(l, externalName)
	}

	return l
}

// TestCreate tests the Create method.
func TestCreate(t *testing.T) {
	t.Parallel()

	licenseKeyRef := secretRef("license-key", "license")

	type args struct {
		ctx context.Context
		mg  *v1alpha1.License
	}

	type want struct {
		creation  managed.ExternalCreation
		errSubstr string
	}

	cases := map[string]struct {
		objects []runtime.Object
		client  *fake.MockLicensesClient
		args    args
		want    want
	}{
		"MissingLicenseSource": {
			objects: []runtime.Object{},
			client:  &fake.MockLicensesClient{},
			args:    args{ctx: context.Background(), mg: newTestLicense("", nil)},
			want:    want{creation: managed.ExternalCreation{}, errSubstr: "licenseKeySecretRef or endpoint must be set"},
		},
		"SetAPIError": {
			objects: []runtime.Object{testSecret("license-key", "default", "license", testLicenseKey)},
			client: &fake.MockLicensesClient{
				SetFn: func(_ *sonar.LicenseSetOptions) (*http.Response, error) {
					return nil, errors.New("boom")
				},
			},
			args: args{ctx: context.Background(), mg: newTestLicense("", licenseKeyRef)},
			want: want{creation: managed.ExternalCreation{}, errSubstr: errSetLicense},
		},
		"Success": {
			objects: []runtime.Object{testSecret("license-key", "default", "license", testLicenseKey)},
			client: &fake.MockLicensesClient{
				SetFn: func(opt *sonar.LicenseSetOptions) (*http.Response, error) {
					if opt == nil || opt.License != testLicenseKey {
						t.Fatalf("Create() unexpected options: %+v", opt)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestLicense("", licenseKeyRef)},
			want: want{creation: managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{
				connectionDetailLicenseKeyKey: []byte(testLicenseKey),
			}}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			scheme := runtime.NewScheme()

			err := corev1.SchemeBuilder.AddToScheme(scheme)
			if err != nil {
				t.Fatalf("AddToScheme() unexpected error: %v", err)
			}

			kubeClient := fakekube.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(tc.objects...).Build()
			e := &external{kube: kubeClient, client: tc.client}

			got, err := e.Create(tc.args.ctx, tc.args.mg)
			controllertest.CheckError(t, "Create", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.creation, got); diff != "" {
				t.Fatalf("Create() mismatch (-want +got):\n%s", diff)
			}

			if name == "Success" {
				if gotExternalName := meta.GetExternalName(tc.args.mg); gotExternalName != externalLicenseName {
					t.Fatalf("Create() external name = %q, want %q", gotExternalName, externalLicenseName)
				}
			}
		})
	}
}

// TestUpdate tests the Update method.
func TestUpdate(t *testing.T) {
	t.Parallel()

	licenseKeyRef := secretRef("license-key", "license")

	type args struct {
		ctx context.Context
		mg  *v1alpha1.License
	}

	type want struct {
		update    managed.ExternalUpdate
		errSubstr string
	}

	cases := map[string]struct {
		objects []runtime.Object
		client  *fake.MockLicensesClient
		args    args
		want    want
	}{
		"MissingLicenseSource": {
			objects: []runtime.Object{},
			client:  &fake.MockLicensesClient{},
			args:    args{ctx: context.Background(), mg: newTestLicense(externalLicenseName, nil)},
			want:    want{update: managed.ExternalUpdate{}, errSubstr: "licenseKeySecretRef or endpoint must be set"},
		},
		"SetAPIError": {
			objects: []runtime.Object{testSecret("license-key", "default", "license", testLicenseKey)},
			client: &fake.MockLicensesClient{
				SetFn: func(_ *sonar.LicenseSetOptions) (*http.Response, error) {
					return nil, errors.New("boom")
				},
			},
			args: args{ctx: context.Background(), mg: newTestLicense(externalLicenseName, licenseKeyRef)},
			want: want{update: managed.ExternalUpdate{}, errSubstr: errSetLicense},
		},
		"Success": {
			objects: []runtime.Object{testSecret("license-key", "default", "license", testLicenseKey)},
			client: &fake.MockLicensesClient{
				SetFn: func(opt *sonar.LicenseSetOptions) (*http.Response, error) {
					if opt == nil || opt.License != testLicenseKey {
						t.Fatalf("Update() unexpected options: %+v", opt)
					}

					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestLicense(externalLicenseName, licenseKeyRef)},
			want: want{update: managed.ExternalUpdate{ConnectionDetails: managed.ConnectionDetails{
				connectionDetailLicenseKeyKey: []byte(testLicenseKey),
			}}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			scheme := runtime.NewScheme()

			err := corev1.SchemeBuilder.AddToScheme(scheme)
			if err != nil {
				t.Fatalf("AddToScheme() unexpected error: %v", err)
			}

			kubeClient := fakekube.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(tc.objects...).Build()
			e := &external{kube: kubeClient, client: tc.client}

			got, err := e.Update(tc.args.ctx, tc.args.mg)
			controllertest.CheckError(t, "Update", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.update, got); diff != "" {
				t.Fatalf("Update() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestDelete tests the Delete method.
func TestDelete(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context
		mg  *v1alpha1.License
	}

	type want struct {
		o         managed.ExternalDelete
		errSubstr string
	}

	cases := map[string]struct {
		client *fake.MockLicensesClient
		args   args
		want   want
	}{
		"UnsetAPIError": {
			client: &fake.MockLicensesClient{
				UnsetLicenseFn: func() (*http.Response, error) {
					return nil, errors.New("boom")
				},
			},
			args: args{ctx: context.Background(), mg: newTestLicense(externalLicenseName, nil)},
			want: want{o: managed.ExternalDelete{}, errSubstr: errUnsetLicense},
		},
		"Success": {
			client: &fake.MockLicensesClient{
				UnsetLicenseFn: func() (*http.Response, error) {
					return controllertest.Response(http.StatusOK), nil
				},
			},
			args: args{ctx: context.Background(), mg: newTestLicense(externalLicenseName, nil)},
			want: want{o: managed.ExternalDelete{}},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := &external{client: tc.client}
			got, err := e.Delete(tc.args.ctx, tc.args.mg)
			controllertest.CheckError(t, "Delete", tc.want.errSubstr, err)

			if tc.want.errSubstr != "" {
				return
			}

			if diff := cmp.Diff(tc.want.o, got); diff != "" {
				t.Fatalf("Delete() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// TestTransportErrorDoesNotLeakLicenseKey tests that a transport failure while
// sending the license key does not put the key in the returned error, which
// crossplane-runtime publishes to conditions, events and logs.
func TestTransportErrorDoesNotLeakLicenseKey(t *testing.T) {
	t.Parallel()

	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() unexpected error: %v", err)
	}

	unreachableURL := "http://" + listener.Addr().String() + "/api"
	_ = listener.Close()

	scheme := runtime.NewScheme()

	err = corev1.SchemeBuilder.AddToScheme(scheme)
	if err != nil {
		t.Fatalf("AddToScheme() unexpected error: %v", err)
	}

	kube := fakekube.NewClientBuilder().WithScheme(scheme).WithRuntimeObjects(testSecret("license-key", "default", "license", testLicenseKey)).Build()
	externalClient := &external{
		kube: kube,
		client: instance.NewLicensesClient(common.Config{
			AuthType: common.PersonalAccessToken,
			Token:    "dummy-token",
			BaseURL:  unreachableURL,
		}),
	}

	_, createErr := externalClient.Create(context.Background(), newTestLicense(externalLicenseName, secretRef("license-key", "license")))
	_, updateErr := externalClient.Update(context.Background(), newTestLicense(externalLicenseName, secretRef("license-key", "license")))

	for operation, gotErr := range map[string]error{"Create": createErr, "Update": updateErr} {
		if gotErr == nil {
			t.Fatalf("%s() expected a transport error, got nil", operation)
		}

		if strings.Contains(gotErr.Error(), testLicenseKey) {
			t.Errorf("%s() error leaks the license key: %q", operation, gotErr.Error())
		}
	}
}

// TestController tests the setup and the connector of the controller.
func TestController(t *testing.T) {
	t.Parallel()

	controllertest.Run[*external](t, newController(), SetupGated)
}
