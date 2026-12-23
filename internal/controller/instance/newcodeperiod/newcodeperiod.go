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

// Package newcodeperiod provides a controller for NewCodePeriod resources.
package newcodeperiod

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// SetupGated adds a controller that reconciles NewCodePeriod managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the NewCodePeriod controller.
func newController() generic.Controller[*v1alpha1.NewCodePeriod] {
	return generic.Controller[*v1alpha1.NewCodePeriod]{
		GVK:    v1alpha1.NewCodePeriodGroupVersionKind,
		Object: &v1alpha1.NewCodePeriod{},
		List:   &v1alpha1.NewCodePeriodList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.NewCodePeriod] {
			return &external{newCodePeriodsClient: instance.NewNewCodePeriodsClient(config)}
		},
		Options: func(client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{
				managed.WithDeterministicExternalName(true),
			}
		},
	}
}

// external implements the managed.TypedExternalClient interface for
// NewCodePeriod resources.
type external struct {
	generic.NopDisconnecter

	// newCodePeriodsClient is used to interact with SonarQube New Code Periods API
	newCodePeriodsClient instance.NewCodePeriodsClient
}

// Observe checks if the external resource exists and if it matches the desired
// state specified by the managed resource. It returns an ExternalObservation
// indicating whether the resource exists,
// whether it is up to date, and any connection details or errors.
func (c *external) Observe(ctx context.Context, newCodePeriod *v1alpha1.NewCodePeriod) (managed.ExternalObservation, error) {
	// Deleting: the instance-wide default new code period is reset on delete;
	// mark the external resource as non-existent so the managed reconciler can
	// remove the finalizer and allow the CR to be deleted.
	if !newCodePeriod.DeletionTimestamp.IsZero() {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	sonarNewCodePeriod, resp, err := c.newCodePeriodsClient.Show(ctx, instance.GenerateInstanceNewCodePeriodsShowOptions()) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, "failed to get instance new code period")
	}

	observation := instance.GenerateInstanceNewCodePeriodObservation(sonarNewCodePeriod)
	newCodePeriod.Status.AtProvider = observation

	newCodePeriod.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: instance.AreInstanceNewCodePeriodsUpToDate(&newCodePeriod.Spec.ForProvider, &observation),
	}, nil
}

// Create sets the instance-wide default new code period based on the desired
// state in the managed resource. It should return an error if the creation
// failed, or nil if it succeeded.
func (c *external) Create(ctx context.Context, newCodePeriod *v1alpha1.NewCodePeriod) (managed.ExternalCreation, error) {
	newCodePeriod.SetConditions(xpv1.Creating())

	resp, err := c.newCodePeriodsClient.Set(ctx, instance.GenerateInstanceNewCodePeriodsSetOptions(&newCodePeriod.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, "failed to set instance new code period")
	}

	return managed.ExternalCreation{}, nil
}

// Update sets the instance-wide default new code period to match the desired
// state in the managed resource. It returns an error if the update failed, or
// nil if it succeeded.
func (c *external) Update(ctx context.Context, newCodePeriod *v1alpha1.NewCodePeriod) (managed.ExternalUpdate, error) {
	resp, err := c.newCodePeriodsClient.Set(ctx, instance.GenerateInstanceNewCodePeriodsSetOptions(&newCodePeriod.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, "failed to update instance new code period")
	}

	return managed.ExternalUpdate{}, nil
}

// Delete unsets the instance-wide default new code period in SonarQube based on
// the given managed resource. It returns any error that occurred during
// deletion.
func (c *external) Delete(ctx context.Context, newCodePeriod *v1alpha1.NewCodePeriod) (managed.ExternalDelete, error) {
	newCodePeriod.SetConditions(xpv1.Deleting())

	resp, err := c.newCodePeriodsClient.Unset(ctx, instance.GenerateInstanceNewCodePeriodsUnsetOptions()) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, "failed to unset instance new code period")
	}

	return managed.ExternalDelete{}, nil
}
