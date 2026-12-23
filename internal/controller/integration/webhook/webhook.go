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

// Package webhook provides a controller for Webhook resources.
package webhook

import (
	"context"
	"fmt"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// errListWebhooks indicates webhook list API call failed.
	errListWebhooks = "cannot list webhooks"
	// errCreateWebhook indicates webhook create API call failed.
	errCreateWebhook = "cannot create webhook"
	// errUpdateWebhook indicates webhook update API call failed.
	errUpdateWebhook = "cannot update webhook"
	// errDeleteWebhook indicates webhook delete API call failed.
	errDeleteWebhook = "cannot delete webhook"
	// errGetSecret indicates HMAC secret retrieval failed.
	errGetSecret = "cannot get webhook secret"

	// errExternalNameNotSet indicates external name is not set.
	errExternalNameNotSet = "external name is not set for Webhook resource %s"

	// connectionDetailSecretKey is the connection detail key for the HMAC
	// signing secret.
	connectionDetailSecretKey = "secret"
)

// SetupGated adds a controller that reconciles Webhook managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the Webhook controller.
func newController() generic.Controller[*v1alpha1.Webhook] {
	return generic.Controller[*v1alpha1.Webhook]{
		GVK:    v1alpha1.WebhookGroupVersionKind,
		Object: &v1alpha1.Webhook{},
		List:   &v1alpha1.WebhookList{},
		NewExternal: func(kube client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.Webhook] {
			return &external{kubeClient: kube, client: integration.NewWebhooksClient(config)}
		},
	}
}

// external implements the ExternalClient interface for Webhook resources.
type external struct {
	generic.NopDisconnecter

	kubeClient client.Client
	client     integration.WebhooksClient
}

// Observe checks whether the Webhook exists in SonarQube and whether
// it is up to date.
func (c *external) Observe(ctx context.Context, webhookCR *v1alpha1.Webhook) (managed.ExternalObservation, error) {
	externalName := meta.GetExternalName(webhookCR)
	if externalName == "" {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	projectKey := ptr.Deref(webhookCR.Spec.ForProvider.ProjectKey, "")

	list, resp, err := c.client.List(ctx, &sonar.WebhooksListOptions{Project: projectKey}) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errListWebhooks)
	}

	found := integration.FindWebhookByKey(list.Webhooks, externalName)
	if found == nil {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	former := webhookCR.Spec.ForProvider.DeepCopy()
	webhookCR.Status.AtProvider = integration.GenerateWebhookObservation(found)
	integration.LateInitializeWebhook(&webhookCR.Spec.ForProvider, &webhookCR.Status.AtProvider)

	webhookCR.SetConditions(xpv1.Available())

	currentSecret, err := c.readSecret(ctx, webhookCR)
	if err != nil {
		return managed.ExternalObservation{
			ResourceExists: true,
		}, err
	}

	savedSecret, err := c.getSavedSecret(ctx, webhookCR)
	if err != nil {
		return managed.ExternalObservation{
			ResourceExists: true,
		}, err
	}

	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        integration.IsWebhookUpToDate(&webhookCR.Spec.ForProvider, &webhookCR.Status.AtProvider, currentSecret, savedSecret),
		ResourceLateInitialized: integration.IsWebhookLateInitialized(former, &webhookCR.Spec.ForProvider),
		ConnectionDetails:       managed.ConnectionDetails{},
	}, nil
}

// Create creates the Webhook in SonarQube and sets the external name
// to the key assigned by the API.
func (c *external) Create(ctx context.Context, webhookCR *v1alpha1.Webhook) (managed.ExternalCreation, error) {
	secret, err := c.readSecret(ctx, webhookCR)
	if err != nil {
		return managed.ExternalCreation{}, err
	}

	projectKey := ptr.Deref(webhookCR.Spec.ForProvider.ProjectKey, "")

	createOptions := integration.GenerateWebhookCreateOptions(&webhookCR.Spec.ForProvider, projectKey, secret)

	result, resp, err := c.client.Create(ctx, createOptions) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(helpers.RedactURLError(err), errCreateWebhook)
	}

	if result == nil || result.Webhook.Key == "" {
		return managed.ExternalCreation{}, errors.New("API response missing webhook key")
	}

	meta.SetExternalName(webhookCR, result.Webhook.Key)

	return managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{connectionDetailSecretKey: []byte(secret)}}, nil
}

// Update updates the Webhook in SonarQube to match the desired state.
func (c *external) Update(ctx context.Context, webhookCR *v1alpha1.Webhook) (managed.ExternalUpdate, error) {
	externalName := meta.GetExternalName(webhookCR)
	if externalName == "" {
		return managed.ExternalUpdate{}, fmt.Errorf(errExternalNameNotSet, webhookCR.Name)
	}

	secret, err := c.readSecret(ctx, webhookCR)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}

	updateOptions := integration.GenerateWebhookUpdateOptions(externalName, &webhookCR.Spec.ForProvider, secret)

	resp, err := c.client.Update(ctx, updateOptions) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(helpers.RedactURLError(err), errUpdateWebhook)
	}

	return managed.ExternalUpdate{ConnectionDetails: managed.ConnectionDetails{connectionDetailSecretKey: []byte(secret)}}, nil
}

// Delete removes the Webhook from SonarQube.
func (c *external) Delete(ctx context.Context, webhookCR *v1alpha1.Webhook) (managed.ExternalDelete, error) {
	webhookCR.Status.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(webhookCR)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	resp, err := c.client.Delete(ctx, &sonar.WebhooksDeleteOptions{Webhook: externalName}) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errDeleteWebhook)
	}

	return managed.ExternalDelete{}, nil
}

// readSecret fetches the HMAC secret value from the referenced Kubernetes
// Secret, returning an empty string when SecretRef is not set.
func (c *external) readSecret(ctx context.Context, webhookCR *v1alpha1.Webhook) (string, error) {
	if webhookCR.Spec.ForProvider.SecretRef == nil {
		return "", nil
	}

	secretValue, err := common.GetTokenValueFromLocalSecret(ctx, c.kubeClient, webhookCR, webhookCR.Spec.ForProvider.SecretRef)
	if err != nil {
		return "", errors.Wrap(err, errGetSecret)
	}

	return *secretValue, nil
}

// getSavedSecret reads the last-applied secret value from the connection
// secret referenced in writeConnectionSecretToRef. Returns an empty
// string (not an error) when the secret or the key is absent.
func (c *external) getSavedSecret(ctx context.Context, webhookCR *v1alpha1.Webhook) (string, error) {
	ref := webhookCR.GetWriteConnectionSecretToReference()
	if ref == nil || ref.Name == "" {
		return "", nil
	}

	val, err := common.GetTokenValueFromLocalSecretReference(ctx, c.kubeClient, webhookCR, ref, connectionDetailSecretKey)
	if err != nil {
		if strings.Contains(err.Error(), common.ErrSecretNotFound) || strings.Contains(err.Error(), common.ErrSecretKeyNotFound) {
			return "", nil
		}

		return "", errors.Wrap(err, "cannot get saved secret")
	}

	return ptr.Deref(val, ""), nil
}
