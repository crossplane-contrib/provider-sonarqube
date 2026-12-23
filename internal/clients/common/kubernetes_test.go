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

package common

import (
	"context"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource/fake"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	fakeclient "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

// newFakeClient creates a fake Kubernetes client for testing.
func newFakeClient(objs ...runtime.Object) client.Client {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)

	clientObjs := make([]client.Object, 0, len(objs))
	for _, obj := range objs {
		if co, ok := obj.(client.Object); ok {
			clientObjs = append(clientObjs, co)
		}
	}

	return fakeclient.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(clientObjs...).
		Build()
}

// TestGetTokenValueFromSecret tests retrieving token values from secrets.
func TestGetTokenValueFromSecret(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx      context.Context
		client   client.Client
		m        resource.Managed
		selector *xpv1.SecretKeySelector
	}

	tests := map[string]struct {
		args        args
		want        *string
		wantErr     bool
		errContains string
	}{
		"NilSelectorReturnsError": {
			args: args{
				ctx:      context.Background(),
				client:   newFakeClient(),
				m:        &fake.Managed{},
				selector: nil,
			},
			want:        nil,
			wantErr:     true,
			errContains: ErrSecretSelectorNil,
		},
		"SecretNotFoundReturnsError": {
			args: args{
				ctx:    context.Background(),
				client: newFakeClient(),
				m:      &fake.Managed{},
				selector: &xpv1.SecretKeySelector{
					SecretReference: xpv1.SecretReference{
						Name:      "nonexistent",
						Namespace: "default",
					},
					Key: "token",
				},
			},
			want:        nil,
			wantErr:     true,
			errContains: ErrSecretNotFound,
		},
		"ForbiddenIsNotReportedAsNotFound": {
			args: args{
				ctx: context.Background(),
				client: fakeclient.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{
					Get: func(_ context.Context, _ client.WithWatch, key client.ObjectKey, _ client.Object, _ ...client.GetOption) error {
						return apierrors.NewForbidden(corev1.Resource("secrets"), key.Name, nil)
					},
				}).Build(),
				m: &fake.Managed{},
				selector: &xpv1.SecretKeySelector{
					SecretReference: xpv1.SecretReference{
						Name:      "restricted",
						Namespace: "default",
					},
					Key: "token",
				},
			},
			want:        nil,
			wantErr:     true,
			errContains: ErrSecretGet,
		},
		"KeyNotFoundReturnsError": {
			args: args{
				ctx: context.Background(),
				client: newFakeClient(&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "my-secret",
						Namespace: "default",
					},
					Data: map[string][]byte{
						"other-key": []byte("value"),
					},
				}),
				m: &fake.Managed{},
				selector: &xpv1.SecretKeySelector{
					SecretReference: xpv1.SecretReference{
						Name:      "my-secret",
						Namespace: "default",
					},
					Key: "token",
				},
			},
			want:        nil,
			wantErr:     true,
			errContains: ErrSecretKeyNotFound,
		},
		"SuccessfulTokenRetrieval": {
			args: args{
				ctx: context.Background(),
				client: newFakeClient(&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "my-secret",
						Namespace: "default",
					},
					Data: map[string][]byte{
						"token": []byte("my-token-value"),
					},
				}),
				m: &fake.Managed{},
				selector: &xpv1.SecretKeySelector{
					SecretReference: xpv1.SecretReference{
						Name:      "my-secret",
						Namespace: "default",
					},
					Key: "token",
				},
			},
			want:    new("my-token-value"),
			wantErr: false,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := GetTokenValueFromSecret(tc.args.ctx, tc.args.client, tc.args.m, tc.args.selector)
			if (err != nil) != tc.wantErr {
				t.Errorf("GetTokenValueFromSecret() error = %v, wantErr %v", err, tc.wantErr)

				return
			}

			if tc.wantErr && tc.errContains != "" {
				if err == nil || !containsString(err.Error(), tc.errContains) {
					t.Errorf("GetTokenValueFromSecret() error = %v, should contain %v", err, tc.errContains)
				}

				return
			}

			if tc.want == nil && got != nil {
				t.Errorf("GetTokenValueFromSecret() = %v, want nil", *got)

				return
			}

			if tc.want != nil && got == nil {
				t.Errorf("GetTokenValueFromSecret() = nil, want %v", *tc.want)

				return
			}

			if tc.want != nil && got != nil && *got != *tc.want {
				t.Errorf("GetTokenValueFromSecret() = %v, want %v", *got, *tc.want)
			}
		})
	}
}

// TestGetTokenValueFromSecretInNamespace tests that namespace-bound secret
// reads refuse selectors pointing at another namespace without reading them.
func TestGetTokenValueFromSecretInNamespace(t *testing.T) {
	t.Parallel()

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "my-secret", Namespace: "tenant-b"},
		Data:       map[string][]byte{"token": []byte("tenant-b-token")},
	}

	tests := map[string]struct {
		namespace   string
		selector    *xpv1.SecretKeySelector
		want        string
		errContains string
	}{
		"NilSelectorReturnsError": {
			namespace:   "tenant-b",
			errContains: ErrSecretSelectorNil,
		},
		"SameNamespaceSucceeds": {
			namespace: "tenant-b",
			selector: &xpv1.SecretKeySelector{
				SecretReference: xpv1.SecretReference{Name: "my-secret", Namespace: "tenant-b"},
				Key:             "token",
			},
			want: "tenant-b-token",
		},
		"CrossNamespaceRejected": {
			namespace: "tenant-a",
			selector: &xpv1.SecretKeySelector{
				SecretReference: xpv1.SecretReference{Name: "my-secret", Namespace: "tenant-b"},
				Key:             "token",
			},
			errContains: ErrSecretCrossNamespace,
		},
		"EmptySelectorNamespaceRejected": {
			namespace: "tenant-b",
			selector: &xpv1.SecretKeySelector{
				SecretReference: xpv1.SecretReference{Name: "my-secret"},
				Key:             "token",
			},
			errContains: ErrSecretCrossNamespace,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kubeClient := fakeclient.NewClientBuilder().WithObjects(secret.DeepCopy()).WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					if key.Namespace != tc.namespace {
						t.Errorf("unexpected Get in namespace %q, want only %q", key.Namespace, tc.namespace)
					}

					return c.Get(ctx, key, obj, opts...)
				},
			}).Build()

			got, err := GetTokenValueFromSecretInNamespace(context.Background(), kubeClient, &fake.Managed{}, tc.namespace, tc.selector)
			if tc.errContains != "" {
				if err == nil || !containsString(err.Error(), tc.errContains) {
					t.Errorf("GetTokenValueFromSecretInNamespace() error = %v, should contain %v", err, tc.errContains)
				}

				return
			}

			if err != nil {
				t.Fatalf("GetTokenValueFromSecretInNamespace() unexpected error: %v", err)
			}

			if got == nil || *got != tc.want {
				t.Errorf("GetTokenValueFromSecretInNamespace() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestGetTokenValueFromLocalSecret tests retrieving token values from local.
func TestGetTokenValueFromLocalSecret(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx    context.Context
		client client.Client
		m      resource.Managed
		l      *xpv1.LocalSecretKeySelector
	}

	tests := map[string]struct {
		args        args
		want        *string
		wantErr     bool
		errContains string
	}{
		"NilSelectorReturnsError": {
			args: args{
				ctx:    context.Background(),
				client: newFakeClient(),
				m:      &fake.Managed{},
				l:      nil,
			},
			want:        nil,
			wantErr:     true,
			errContains: ErrSecretSelectorNil,
		},
		"SuccessfulLocalTokenRetrieval": {
			args: args{
				ctx: context.Background(),
				client: newFakeClient(&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "local-secret",
						Namespace: "test-ns",
					},
					Data: map[string][]byte{
						"token": []byte("local-token-value"),
					},
				}),
				m: &fake.Managed{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: "test-ns",
					},
				},
				l: &xpv1.LocalSecretKeySelector{
					LocalSecretReference: xpv1.LocalSecretReference{
						Name: "local-secret",
					},
					Key: "token",
				},
			},
			want:    new("local-token-value"),
			wantErr: false,
		},
		"SecretNotFoundReturnsError": {
			args: args{
				ctx:    context.Background(),
				client: newFakeClient(),
				m: &fake.Managed{
					ObjectMeta: metav1.ObjectMeta{
						Namespace: "test-ns",
					},
				},
				l: &xpv1.LocalSecretKeySelector{
					LocalSecretReference: xpv1.LocalSecretReference{
						Name: "nonexistent",
					},
					Key: "token",
				},
			},
			want:        nil,
			wantErr:     true,
			errContains: ErrSecretNotFound,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := GetTokenValueFromLocalSecret(tc.args.ctx, tc.args.client, tc.args.m, tc.args.l)
			if (err != nil) != tc.wantErr {
				t.Errorf("GetTokenValueFromLocalSecret() error = %v, wantErr %v", err, tc.wantErr)

				return
			}

			if tc.wantErr && tc.errContains != "" {
				if err == nil || !containsString(err.Error(), tc.errContains) {
					t.Errorf("GetTokenValueFromLocalSecret() error = %v, should contain %v", err, tc.errContains)
				}

				return
			}

			if tc.want == nil && got != nil {
				t.Errorf("GetTokenValueFromLocalSecret() = %v, want nil", *got)

				return
			}

			if tc.want != nil && got == nil {
				t.Errorf("GetTokenValueFromLocalSecret() = nil, want %v", *tc.want)

				return
			}

			if tc.want != nil && got != nil && *got != *tc.want {
				t.Errorf("GetTokenValueFromLocalSecret() = %v, want %v", *got, *tc.want)
			}
		})
	}
}

// containsString checks if a string contains a substring.
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || substr == "" ||
		(s != "" && substr != "" && findSubstring(s, substr)))
}

// findSubstring checks if a substring exists in a string.
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}

	return false
}

// TestGetSavedConnectionValue tests reading values of the connection secret.
func TestGetSavedConnectionValue(t *testing.T) {
	t.Parallel()

	const (
		namespace = "default"
		saved     = "connection"
	)

	ref := func(name string) *xpv1.LocalSecretReference {
		return &xpv1.LocalSecretReference{Name: name}
	}

	cases := map[string]struct {
		ref     *xpv1.LocalSecretReference
		key     string
		getErr  error
		want    string
		wantErr string
	}{
		"Saved":         {ref: ref(saved), key: "token", want: "value"},
		"NoReference":   {key: "token"},
		"EmptyName":     {ref: ref(""), key: "token"},
		"MissingSecret": {ref: ref("absent"), key: "token"},
		"MissingKey":    {ref: ref(saved), key: "absent"},
		"GetError":      {ref: ref(saved), key: "token", getErr: apierrors.NewServiceUnavailable("boom"), wantErr: ErrSecretGet},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := fakeclient.NewClientBuilder().WithObjects(
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: saved, Namespace: namespace},
					Data:       map[string][]byte{"token": []byte("value")},
				},
			).WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, kube client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					if tc.getErr != nil {
						return tc.getErr
					}

					return kube.Get(ctx, key, obj, opts...)
				},
			}).Build()

			managedResource := &fake.ModernManaged{ObjectMeta: metav1.ObjectMeta{Namespace: namespace}}
			managedResource.SetWriteConnectionSecretToReference(tc.ref)

			got, err := GetSavedConnectionValue(context.Background(), kube, managedResource, tc.key)
			if (err != nil) != (tc.wantErr != "") || (err != nil && !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("GetSavedConnectionValue() error = %v, want %q", err, tc.wantErr)
			}

			if got != tc.want {
				t.Errorf("GetSavedConnectionValue() = %q, want %q", got, tc.want)
			}
		})
	}
}
