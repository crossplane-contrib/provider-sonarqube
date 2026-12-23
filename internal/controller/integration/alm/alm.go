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

// Package alm provides the controllers of the ALM settings resources: ALMAzure,
// ALMBitbucket, ALMBitbucketCloud, ALMGitHub and ALMGitLab.
package alm

import (
	"context"
	stderrors "errors"
	"fmt"
	"maps"
	"net/http"
	"strings"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// errExternalNameNotSet indicates the external name is not set.
const errExternalNameNotSet = "external name is not set for %s resource %s"

// credential is a secret value sent to SonarQube with an ALM setting.
type credential struct {
	// label names the credential in errors.
	label string
	// connectionKey is the key of the credential in the connection secret.
	connectionKey string
	// ref selects the credential in the namespace of the resource.
	ref *xpv1.LocalSecretKeySelector
	// optional allows ref to be nil and the credential to be empty.
	optional bool
}

// credentialValues holds credential values by connection key. It has an entry
// for every credential of the kind, empty when the value is not set.
type credentialValues map[string]string

// connectionDetails returns the values as connection details.
func (v credentialValues) connectionDetails() managed.ConnectionDetails {
	details := make(managed.ConnectionDetails, len(v))
	for key, value := range v {
		details[key] = []byte(value)
	}

	return details
}

// kind describes how managed resources of type T map to ALM settings.
type kind[T resource.ModernManaged] struct {
	// gvk is the group, version and kind of T.
	gvk schema.GroupVersionKind
	// object is an empty T.
	object T
	// list is an empty list of T.
	list resource.ManagedList
	// key returns the desired key of the ALM setting.
	key func(setting T) string
	// credentials returns the credentials of the resource.
	credentials func(setting T) []credential
	// observe finds the definition with the given key and copies it to the
	// status of the resource. upToDate reports whether it matches the spec.
	observe func(setting T, definitions *sonar.AlmSettingsListDefinitions, key string) (found, upToDate bool)
	// create creates the ALM setting.
	create func(ctx context.Context, settings integration.ALMSettingsClient, setting T, values credentialValues) (*http.Response, error)
	// update updates the ALM setting with the given key, and renames it when
	// newKey is not empty.
	update func(ctx context.Context, settings integration.ALMSettingsClient, setting T, key, newKey string, values credentialValues) (*http.Response, error)
}

// SetupGated adds the controllers of every ALM kind with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return stderrors.Join(
		azure().controller().SetupGated(mgr, options),
		bitbucket().controller().SetupGated(mgr, options),
		bitbucketCloud().controller().SetupGated(mgr, options),
		gitHub().controller().SetupGated(mgr, options),
		gitLab().controller().SetupGated(mgr, options),
	)
}

// controller returns the description of the controller of the kind.
func (k kind[T]) controller() generic.Controller[T] {
	return generic.Controller[T]{
		GVK:    k.gvk,
		Object: k.object,
		List:   k.list,
		NewExternal: func(kube client.Client, config common.Config) managed.TypedExternalClient[T] {
			return &external[T]{kind: k, kubeClient: kube, settingsClient: integration.NewALMSettingsClient(config)}
		},
		Options: func(kube client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{helpers.WithSpecExternalName(kube, k.key)}
		},
	}
}

// external observes and manipulates the ALM settings of one kind. It
// implements managed.TypedExternalClient.
type external[T resource.ModernManaged] struct {
	generic.NopDisconnecter

	kind           kind[T]
	kubeClient     client.Client
	settingsClient integration.ALMSettingsClient
}

// Observe reports whether the ALM setting exists and matches the spec and the
// referenced credentials. SonarQube never returns credentials, so they are
// compared with the ones saved in the connection secret.
func (c *external[T]) Observe(ctx context.Context, setting T) (managed.ExternalObservation, error) {
	externalName := meta.GetExternalName(setting)
	if externalName == "" {
		return managed.ExternalObservation{}, nil
	}

	values, err := c.readCredentials(ctx, setting)
	if err != nil {
		return managed.ExternalObservation{}, err
	}

	saved, err := c.readSavedCredentials(ctx, setting)
	if err != nil {
		return managed.ExternalObservation{}, err
	}

	definitions, resp, err := c.settingsClient.ListDefinitions(ctx) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, "cannot list ALM settings definitions from SonarQube API")
	}

	found, upToDate := c.kind.observe(setting, definitions, externalName)
	if !found {
		return managed.ExternalObservation{}, nil
	}

	setting.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:    true,
		ResourceUpToDate:  upToDate && maps.Equal(values, saved),
		ConnectionDetails: managed.ConnectionDetails{},
	}, nil
}

// Create creates the ALM setting, sets the external name of the resource to
// its key, and returns the credentials as connection details.
func (c *external[T]) Create(ctx context.Context, setting T) (managed.ExternalCreation, error) {
	values, err := c.readCredentials(ctx, setting)
	if err != nil {
		return managed.ExternalCreation{}, err
	}

	resp, err := c.kind.create(ctx, c.settingsClient, setting, values) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrapf(helpers.RedactURLError(err), "cannot create %s resource in SonarQube API", c.kind.gvk.Kind)
	}

	meta.SetExternalName(setting, c.kind.key(setting))

	return managed.ExternalCreation{ConnectionDetails: values.connectionDetails()}, nil
}

// Update updates the ALM setting and returns the credentials as connection
// details. When the key changes, it persists the new external name.
func (c *external[T]) Update(ctx context.Context, setting T) (managed.ExternalUpdate, error) {
	externalName := meta.GetExternalName(setting)
	if externalName == "" {
		return managed.ExternalUpdate{}, fmt.Errorf(errExternalNameNotSet, c.kind.gvk.Kind, setting.GetName())
	}

	values, err := c.readCredentials(ctx, setting)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}

	newKey := c.kind.key(setting)
	if newKey == externalName {
		newKey = ""
	}

	resp, err := c.kind.update(ctx, c.settingsClient, setting, externalName, newKey, values) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrapf(helpers.RedactURLError(err), "cannot update %s resource in SonarQube API", c.kind.gvk.Kind)
	}

	if newKey != "" {
		meta.SetExternalName(setting, newKey)

		kubeErr := c.kubeClient.Update(ctx, setting)
		if kubeErr != nil {
			return managed.ExternalUpdate{}, errors.Wrap(kubeErr, "cannot update external name annotation after key change")
		}
	}

	return managed.ExternalUpdate{ConnectionDetails: values.connectionDetails()}, nil
}

// Delete deletes the ALM setting. It does nothing without an external name.
func (c *external[T]) Delete(ctx context.Context, setting T) (managed.ExternalDelete, error) {
	setting.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(setting)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	resp, err := c.settingsClient.Delete(ctx, &sonar.AlmSettingsDeleteOptions{Key: externalName}) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	return managed.ExternalDelete{}, errors.Wrapf(err, "cannot delete %s resource in SonarQube API", c.kind.gvk.Kind)
}

// readCredentials returns the credentials referenced by the resource. It
// returns an error if a required one is missing or empty.
func (c *external[T]) readCredentials(ctx context.Context, setting T) (credentialValues, error) {
	values := credentialValues{}

	for _, cred := range c.kind.credentials(setting) {
		if cred.optional && cred.ref == nil {
			values[cred.connectionKey] = ""

			continue
		}

		value, err := common.GetTokenValueFromLocalSecret(ctx, c.kubeClient, setting, cred.ref)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot get %s from secret reference", cred.label)
		}

		if !cred.optional && ptr.Deref(value, "") == "" {
			return nil, errors.Errorf("%s is empty or not provided", cred.label)
		}

		values[cred.connectionKey] = ptr.Deref(value, "")
	}

	return values, nil
}

// readSavedCredentials returns the credentials saved in the connection secret
// of the resource. The ones that were never saved are empty.
func (c *external[T]) readSavedCredentials(ctx context.Context, setting T) (credentialValues, error) {
	values := credentialValues{}
	ref := setting.GetWriteConnectionSecretToReference()

	for _, cred := range c.kind.credentials(setting) {
		values[cred.connectionKey] = ""

		if ref == nil || ref.Name == "" {
			continue
		}

		value, err := common.GetTokenValueFromLocalSecretReference(ctx, c.kubeClient, setting, ref, cred.connectionKey)
		if err != nil {
			if strings.Contains(err.Error(), common.ErrSecretNotFound) || strings.Contains(err.Error(), common.ErrSecretKeyNotFound) {
				continue
			}

			return nil, errors.Wrapf(err, "cannot get saved %s", cred.label)
		}

		values[cred.connectionKey] = ptr.Deref(value, "")
	}

	return values, nil
}
