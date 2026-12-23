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

	"github.com/crossplane/crossplane-runtime/v2/pkg/errors"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// ErrSecretNotFound is the error string used when a secret cannot be found.
	ErrSecretNotFound = "Cannot find referenced secret"
	// ErrSecretGet is the error string used when a secret cannot be read for
	// any other reason, such as missing RBAC permissions.
	ErrSecretGet = "Cannot get referenced secret"
	// ErrSecretKeyNotFound is the error string used when a key in a secret cannot
	// be found.
	ErrSecretKeyNotFound = "Cannot find key in referenced secret"
	// ErrSecretSelectorNil is the error string used when a secret selector
	// is nil.
	ErrSecretSelectorNil = "Secret selector is nil"
	// ErrSecretCrossNamespace is the error string used when a namespaced
	// object references a secret outside of its own namespace.
	ErrSecretCrossNamespace = "Referenced secret must be in the same namespace as the referencing object"
)

// GetTokenValueFromSecret retrieves the token value from the referenced secret.
func GetTokenValueFromSecret(ctx context.Context, kubeClient client.Client, m resource.Managed, selector *xpv1.SecretKeySelector) (*string, error) {
	if selector == nil {
		return nil, errors.Errorf(ErrSecretSelectorNil)
	}

	secret := &corev1.Secret{}

	err := kubeClient.Get(ctx, types.NamespacedName{Name: selector.Name, Namespace: selector.Namespace}, secret)
	if apierrors.IsNotFound(err) {
		return nil, errors.Wrap(err, ErrSecretNotFound)
	}

	if err != nil {
		return nil, errors.Wrap(err, ErrSecretGet)
	}

	value := secret.Data[selector.Key]
	if value == nil {
		return nil, errors.Errorf(ErrSecretKeyNotFound)
	}

	data := string(value)

	return &data, nil
}

// GetTokenValueFromSecretInNamespace retrieves the token value from the
// referenced secret, refusing the read when the selector targets a namespace
// other than the given one. Use it for selectors carried by namespaced
// objects, so a tenant cannot make the provider read Secrets from other
// namespaces. The mismatch is rejected rather than rewritten so that
// misconfigured references surface instead of silently resolving elsewhere.
func GetTokenValueFromSecretInNamespace(ctx context.Context, kubeClient client.Client, managedResource resource.Managed, namespace string, selector *xpv1.SecretKeySelector) (*string, error) {
	if selector == nil {
		return nil, errors.Errorf(ErrSecretSelectorNil)
	}

	if selector.Namespace != namespace {
		return nil, errors.Errorf("%s: secret namespace %q, expected %q", ErrSecretCrossNamespace, selector.Namespace, namespace)
	}

	return GetTokenValueFromSecret(ctx, kubeClient, managedResource, selector)
}

// GetTokenValueFromLocalSecret retrieves the token value from a local secret
// in the same namespace as the managed resource.
func GetTokenValueFromLocalSecret(ctx context.Context, kubeClient client.Client, managedResource resource.Managed, localSelector *xpv1.LocalSecretKeySelector) (*string, error) {
	if localSelector == nil {
		return nil, errors.Errorf(ErrSecretSelectorNil)
	}

	return GetTokenValueFromSecret(ctx, kubeClient, managedResource, &xpv1.SecretKeySelector{
		Key: localSelector.Key,
		SecretReference: xpv1.SecretReference{
			Name:      localSelector.Name,
			Namespace: managedResource.GetNamespace(),
		},
	})
}

// GetTokenValueFromLocalSecretReference retrieves the token value from a
// local secret in the same namespace as the managed resource.
func GetTokenValueFromLocalSecretReference(ctx context.Context, kubeClient client.Client, managedResource resource.Managed, localSelector *xpv1.LocalSecretReference, key string) (*string, error) {
	if localSelector == nil {
		return nil, errors.Errorf(ErrSecretSelectorNil)
	}

	return GetTokenValueFromSecret(ctx, kubeClient, managedResource, &xpv1.SecretKeySelector{
		Key: key,
		SecretReference: xpv1.SecretReference{
			Name:      localSelector.Name,
			Namespace: managedResource.GetNamespace(),
		},
	})
}

// GetSavedConnectionValue returns the value of key in the connection secret of
// managedResource. The value is empty when the resource has no connection
// secret reference, or when the secret or key does not exist.
func GetSavedConnectionValue(ctx context.Context, kubeClient client.Client, managedResource resource.ModernManaged, key string) (string, error) {
	ref := managedResource.GetWriteConnectionSecretToReference()
	if ref == nil || ref.Name == "" {
		return "", nil
	}

	value, err := GetTokenValueFromLocalSecretReference(ctx, kubeClient, managedResource, ref, key)
	if err != nil {
		if strings.Contains(err.Error(), ErrSecretNotFound) || strings.Contains(err.Error(), ErrSecretKeyNotFound) {
			return "", nil
		}

		return "", err
	}

	return *value, nil
}
