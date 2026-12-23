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

// Package usertoken provides a controller for UserToken resources.
package usertoken

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// errObserveToken indicates UserToken observation failed.
	errObserveToken = "cannot observe SonarQube UserToken"
	// errCreateToken indicates UserToken creation failed.
	errCreateToken = "cannot create SonarQube UserToken"
	// errDeleteToken indicates UserToken deletion failed.
	errDeleteToken = "cannot delete SonarQube UserToken"
	// errRenewToken indicates UserToken revocation during renewal failed.
	errRenewToken = "cannot renew SonarQube UserToken"
	// errRegenerateToken indicates UserToken regeneration after revoke failed.
	errRegenerateToken = "cannot regenerate SonarQube UserToken after revoke"

	// connectionSecretTokenKey is the key used in the connection secret.
	connectionSecretTokenKey = "token"
)

// SetupGated adds a controller that reconciles UserToken managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the UserToken controller.
func newController() generic.Controller[*v1alpha1.UserToken] {
	return generic.Controller[*v1alpha1.UserToken]{
		GVK:    v1alpha1.UserTokenGroupVersionKind,
		Object: &v1alpha1.UserToken{},
		List:   &v1alpha1.UserTokenList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.UserToken] {
			return &external{client: iam.NewUserTokensClient(config)}
		},
	}
}

// external implements the ExternalClient interface for UserToken resources.
type external struct {
	generic.NopDisconnecter

	client iam.UserTokensClient
}

// Observe checks whether the token exists in SonarQube and populates
// status.atProvider.
func (c *external) Observe(ctx context.Context, usertoken *v1alpha1.UserToken) (managed.ExternalObservation, error) {
	externalName := meta.GetExternalName(usertoken)
	if externalName == "" {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	result, resp, err := c.client.Search(ctx, iam.GenerateUserTokenSearchOptions(&usertoken.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserveToken)
	}

	found := iam.FindUserToken(result, externalName)
	if found == nil {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	usertoken.Status.AtProvider = iam.GenerateUserTokenObservation(found)
	usertoken.Status.AtProvider.RenewAt = iam.ComputeRenewAt(
		usertoken.Status.AtProvider.ExpirationDate,
		usertoken.Spec.ForProvider.RenewBeforeDays,
	)

	former := usertoken.Spec.ForProvider.DeepCopy()
	iam.LateInitializeUserToken(&usertoken.Spec.ForProvider, &usertoken.Status.AtProvider)
	usertoken.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        iam.IsUserTokenUpToDate(&usertoken.Spec.ForProvider, &usertoken.Status.AtProvider),
		ResourceLateInitialized: iam.IsUserTokenLateInitialized(former, &usertoken.Spec.ForProvider),
		ConnectionDetails:       managed.ConnectionDetails{},
	}, nil
}

// Create generates a new token in SonarQube and stores the token value in
// the connection secret.
func (c *external) Create(ctx context.Context, usertoken *v1alpha1.UserToken) (managed.ExternalCreation, error) {
	usertoken.Status.SetConditions(xpv1.Creating())

	generated, resp, err := c.client.Generate(ctx, iam.GenerateUserTokenCreateOptions(&usertoken.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreateToken)
	}

	meta.SetExternalName(usertoken, generated.Name)

	return managed.ExternalCreation{
		ConnectionDetails: managed.ConnectionDetails{
			connectionSecretTokenKey: []byte(generated.Token),
		},
	}, nil
}

// Update is only triggered for RenewalPeriodDays mode when the token has
// expired or proactive rotation is due. It revokes the old token and
// immediately generates a replacement, returning the new value in
// ConnectionDetails so the secret is refreshed atomically in one reconcile.
func (c *external) Update(ctx context.Context, usertoken *v1alpha1.UserToken) (managed.ExternalUpdate, error) {
	externalName := meta.GetExternalName(usertoken)
	if externalName == "" {
		return managed.ExternalUpdate{}, errors.New("cannot renew UserToken without external name")
	}

	revokeResp, err := c.client.Revoke(ctx, iam.GenerateUserTokenRevokeOptions(externalName, &usertoken.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(revokeResp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errRenewToken)
	}

	generated, generateResp, err := c.client.Generate(ctx, iam.GenerateUserTokenCreateOptions(&usertoken.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(generateResp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errRegenerateToken)
	}

	meta.SetExternalName(usertoken, generated.Name)

	return managed.ExternalUpdate{
		ConnectionDetails: managed.ConnectionDetails{
			connectionSecretTokenKey: []byte(generated.Token),
		},
	}, nil
}

// Delete revokes the token in SonarQube.
func (c *external) Delete(ctx context.Context, usertoken *v1alpha1.UserToken) (managed.ExternalDelete, error) {
	usertoken.Status.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(usertoken)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	resp, err := c.client.Revoke(ctx, iam.GenerateUserTokenRevokeOptions(externalName, &usertoken.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errDeleteToken)
	}

	return managed.ExternalDelete{}, nil
}
