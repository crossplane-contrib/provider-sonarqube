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

// Package license provides a controller for License resources.
package license

import (
	"context"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	instance "github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// errGetLicense indicates the SonarQube license could not be retrieved.
	errGetLicense = "cannot get SonarQube license"
	// errSetLicense indicates the SonarQube license could not be set.
	errSetLicense = "cannot set SonarQube license"
	// errUnsetLicense indicates the SonarQube license could not be unset.
	errUnsetLicense = "cannot unset SonarQube license"
	// errGetLicenseKey indicates the license key could not be resolved
	// from its configured source (secret reference or endpoint).
	errGetLicenseKey = "cannot resolve license key"

	// externalLicenseName is the fixed external name for the
	// singleton license resource.
	externalLicenseName = "license"

	// connectionDetailLicenseKeyKey is the connection secret key under which
	// the license key that was last applied to SonarQube is stored.
	connectionDetailLicenseKeyKey = "licenseKey"
)

// SetupGated adds a controller that reconciles License resources,
// registered behind a gate so it only runs when the gate is opened.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the License controller.
func newController() generic.Controller[*v1alpha1.License] {
	return generic.Controller[*v1alpha1.License]{
		GVK:    v1alpha1.LicenseGroupVersionKind,
		Object: &v1alpha1.License{},
		List:   &v1alpha1.LicenseList{},
		NewExternal: func(kube client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.License] {
			return &external{
				kube:   kube,
				client: instance.NewLicensesClient(config),
			}
		},
		Options: func(client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{
				managed.WithDeterministicExternalName(true),
			}
		},
	}
}

// external implements the ExternalClient interface for License resources.
type external struct {
	generic.NopDisconnecter

	kube   client.Client
	client instance.LicensesClient
}

// Create creates the License external resource using the SonarQube API.
func (c *external) Create(ctx context.Context, license *v1alpha1.License) (managed.ExternalCreation, error) {
	license.SetConditions(xpv1.Creating())

	licenseKey, err := c.resolveLicenseKey(ctx, license)
	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errGetLicenseKey)
	}

	resp, err := c.client.Set(ctx, &sonar.LicenseSetOptions{License: ptr.Deref(licenseKey, "")}) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(helpers.RedactURLError(err), errSetLicense)
	}

	meta.SetExternalName(license, externalLicenseName)

	return managed.ExternalCreation{
		ConnectionDetails: managed.ConnectionDetails{
			connectionDetailLicenseKeyKey: []byte(ptr.Deref(licenseKey, "")),
		},
	}, nil
}

// Update updates the License corresponding external resource to reflect the
// desired state of the managed resource.
func (c *external) Update(ctx context.Context, license *v1alpha1.License) (managed.ExternalUpdate, error) {
	licenseKey, err := c.resolveLicenseKey(ctx, license)
	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, errGetLicenseKey)
	}

	resp, err := c.client.Set(ctx, &sonar.LicenseSetOptions{License: ptr.Deref(licenseKey, "")}) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(helpers.RedactURLError(err), errSetLicense)
	}

	return managed.ExternalUpdate{
		ConnectionDetails: managed.ConnectionDetails{
			connectionDetailLicenseKeyKey: []byte(ptr.Deref(licenseKey, "")),
		},
	}, nil
}

// Delete deletes the License corresponding external resource using the
// SonarQube API.
func (c *external) Delete(ctx context.Context, license *v1alpha1.License) (managed.ExternalDelete, error) {
	license.SetConditions(xpv1.Deleting())

	resp, err := c.client.UnsetLicense(ctx) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errUnsetLicense)
	}

	return managed.ExternalDelete{}, nil
}
