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

// Package settings provides a controller for Settings resources.
package settings

import (
	"context"

	stderrors "errors"

	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// SetupGated adds a controller that reconciles Settings managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the Settings controller.
func newController() generic.Controller[*v1alpha1.Settings] {
	return generic.Controller[*v1alpha1.Settings]{
		GVK:    v1alpha1.SettingsGroupVersionKind,
		Object: &v1alpha1.Settings{},
		List:   &v1alpha1.SettingsList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.Settings] {
			return &external{settingsClient: instance.NewSettingsClient(config)}
		},
		Options: func(client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{
				managed.WithDeterministicExternalName(true),
			}
		},
	}
}

// external implements the managed.TypedExternalClient interface for Settings
// resources.
type external struct {
	generic.NopDisconnecter

	// settingsClient is used to interact with SonarQube Settings API
	settingsClient instance.SettingsClient
}

// Observe checks if the external resource exists and if it matches the desired
// state specified by the managed resource. It returns an ExternalObservation
// indicating whether the resource exists,
// whether it is up to date, and any connection details or errors.
func (c *external) Observe(ctx context.Context, settings *v1alpha1.Settings) (managed.ExternalObservation, error) {
	// Deleting: SonarQube settings cannot be deleted; mark the
	// external resource as non-existent so the managed reconciler can
	// remove the finalizer and allow the CR to be deleted.
	if !settings.DeletionTimestamp.IsZero() {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	sonarSettings, resp, err := c.settingsClient.Values(ctx, instance.GenerateSettingsValuesOptions(&settings.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, "failed to get settings values")
	}

	observation := instance.GenerateSettingsObservation(sonarSettings)
	settings.Status.AtProvider = observation

	settings.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:   true,
		ResourceUpToDate: instance.AreSettingsUpToDate(settings.Spec.ForProvider, observation),
	}, nil
}

// Create sets the SonarQube Settings based on the desired state in the managed
// resource. It should return an error if the creation failed,
// or nil if it succeeded.
func (c *external) Create(ctx context.Context, settings *v1alpha1.Settings) (managed.ExternalCreation, error) {
	settings.SetConditions(xpv1.Creating())

	errs := make([]error, 0, len(settings.Spec.ForProvider.Settings))

	// Iterate over the settings in the CR and create them in SonarQube using the settingsClient.
	for key, params := range settings.Spec.ForProvider.Settings {
		settingSetOptions := instance.GenerateSettingSetOptions(key, params, settings.Spec.ForProvider.Component)

		resp, err := c.settingsClient.Set(ctx, settingSetOptions) //nolint:bodyclose // closed via helpers.CloseBody
		if err != nil {
			errs = append(errs, errors.Errorf("failed to set setting %s: %s", key, err.Error()))
		}

		helpers.CloseBody(resp)
	}

	// Since there is no external name to return or connection details to provide, we can return an empty ExternalCreation and no error.
	if len(errs) == 0 {
		return managed.ExternalCreation{}, nil
	}

	if len(errs) == 1 {
		return managed.ExternalCreation{}, errs[0]
	}

	return managed.ExternalCreation{}, stderrors.Join(errs...)
}

// Update checks for any differences between the desired state in the managed
// resource and the observed state in SonarQube. If there are differences,
// it updates the SonarQube settings to match the desired state.
// It returns an error if the update failed, or nil if it succeeded.
func (c *external) Update(ctx context.Context, settings *v1alpha1.Settings) (managed.ExternalUpdate, error) {
	// Update out of date settings
	updateErrors := c.updateOutOfDateSettings(ctx, settings)
	// Reset obsolete settings
	updateErrors = append(updateErrors, c.resetObsoleteSettings(ctx, settings)...)

	if len(updateErrors) == 0 {
		return managed.ExternalUpdate{}, nil
	}

	if len(updateErrors) == 1 {
		return managed.ExternalUpdate{}, updateErrors[0]
	}

	return managed.ExternalUpdate{}, stderrors.Join(updateErrors...)
}

// Delete resets the settings in SonarQube based on the given managed resource.
// It returns any error that occurred during deletion.
func (c *external) Delete(ctx context.Context, settings *v1alpha1.Settings) (managed.ExternalDelete, error) {
	settings.SetConditions(xpv1.Deleting())

	// Reset the settings and then delete the resource. This ensures that we don't leave any orphaned settings in SonarQube after the resource is deleted.
	settingsResetOptions := instance.GenerateSettingsResetOptions(settings.Spec.ForProvider)

	resp, err := c.settingsClient.Reset(ctx, settingsResetOptions) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, "failed to reset settings during deletion")
	}

	return managed.ExternalDelete{}, nil
}

// updateOutOfDateSettings updates settings that are out of date by comparing
// the desired settings in the CR with the observed settings in SonarQube.
func (c *external) updateOutOfDateSettings(ctx context.Context, settings *v1alpha1.Settings) []error {
	var updateErrors []error

	for key, params := range settings.Spec.ForProvider.Settings {
		if !instance.IsSettingUpToDate(params, settings.Status.AtProvider.Settings[key]) {
			settingSetOptions := instance.GenerateSettingSetOptions(key, params, settings.Spec.ForProvider.Component)

			resp, err := c.settingsClient.Set(ctx, settingSetOptions) //nolint:bodyclose // closed via helpers.CloseBody
			if err != nil {
				updateErrors = append(updateErrors, errors.Errorf("failed to update setting %s: %s", key, err.Error()))
			}

			helpers.CloseBody(resp)
		}
	}

	return updateErrors
}

// resetObsoleteSettings resets any settings that are not in the desired
// settings in the CR. This ensures that any settings that were manually changed
// in SonarQube or removed from the CR are reset to their default values.
func (c *external) resetObsoleteSettings(ctx context.Context, settings *v1alpha1.Settings) []error {
	var resetErrors []error

	toResetList := make([]string, 0)

	for key := range settings.Status.AtProvider.Settings {
		if _, exists := settings.Spec.ForProvider.Settings[key]; !exists {
			toResetList = append(toResetList, key)
		}
	}

	if len(toResetList) > 0 {
		settingsResetOptions := instance.GenerateSettingsResetOptionsFromList(toResetList, settings.Spec.ForProvider.Component)

		resp, err := c.settingsClient.Reset(ctx, settingsResetOptions) //nolint:bodyclose // closed via helpers.CloseBody
		defer helpers.CloseBody(resp)

		if err != nil {
			resetErrors = append(resetErrors, errors.Errorf("failed to reset settings that are not in the desired state: %s", err.Error()))
		}
	}

	return resetErrors
}
