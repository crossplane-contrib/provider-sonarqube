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

// Package devopspermissionmapping provides a controller for
// DevOpsPermissionMapping resources.
package devopspermissionmapping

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
	// errObserveMapping indicates the permission mappings could not be read.
	errObserveMapping = "cannot get DevOps platform permission mappings"
	// errCreateMapping indicates permission mapping creation failed.
	errCreateMapping = "cannot create DevOps platform permission mapping"
	// errUpdateMapping indicates permission mapping update failed.
	errUpdateMapping = "cannot update DevOps platform permission mapping"
	// errDeleteMapping indicates permission mapping deletion failed.
	errDeleteMapping = "cannot delete DevOps platform permission mapping"
	// errExternalName indicates the external name does not designate the role
	// of the spec.
	errExternalName = "external name %q does not match spec.forProvider.role %q"
)

// SetupGated adds a controller that reconciles DevOpsPermissionMapping managed
// resources with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the DevOpsPermissionMapping
// controller.
func newController() generic.Controller[*v1alpha1.DevOpsPermissionMapping] {
	return generic.Controller[*v1alpha1.DevOpsPermissionMapping]{
		GVK:    v1alpha1.DevOpsPermissionMappingGroupVersionKind,
		Object: &v1alpha1.DevOpsPermissionMapping{},
		List:   &v1alpha1.DevOpsPermissionMappingList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.DevOpsPermissionMapping] {
			return &external{client: iam.NewDevOpsPermissionMappingsClient(config)}
		},
		// The external name is the role, never metadata.name: a resource named
		// after a role must not take over its mapping.
		Options: func(kube client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{
				helpers.WithSpecExternalName(kube, func(mapping *v1alpha1.DevOpsPermissionMapping) string {
					return mapping.Spec.ForProvider.Role
				}),
			}
		},
	}
}

// external implements the ExternalClient interface for
// DevOpsPermissionMapping resources.
type external struct {
	generic.NopDisconnecter

	// client is used to interact with the SonarQube permission mapping API.
	client iam.DevOpsPermissionMappingsClient
}

// Observe observes the permission mapping of the role.
//
// The mapping of a built-in role cannot be deleted, so it is reported as
// absent while the resource is being deleted, which lets the deletion complete.
func (c *external) Observe(ctx context.Context, mapping *v1alpha1.DevOpsPermissionMapping) (managed.ExternalObservation, error) {
	externalName := meta.GetExternalName(mapping)
	if externalName == "" {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	params := &mapping.Spec.ForProvider
	if externalName != params.Role {
		return managed.ExternalObservation{}, errors.Errorf(errExternalName, externalName, params.Role)
	}

	observed, found, err := iam.FindDevOpsPermissionMapping(ctx, c.client, params.Platform, params.Role)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, errObserveMapping)
	}

	if !found {
		mapping.Status.AtProvider = v1alpha1.DevOpsPermissionMappingObservation{}

		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	if observed.BaseRole && meta.WasDeleted(mapping) {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	mapping.Status.AtProvider = iam.GenerateDevOpsPermissionMappingObservation(observed)
	mapping.SetConditions(xpv1.Available())

	return managed.ExternalObservation{
		ResourceExists:    true,
		ResourceUpToDate:  iam.IsDevOpsPermissionMappingUpToDate(params, observed),
		ConnectionDetails: managed.ConnectionDetails{},
	}, nil
}

// Create creates the permission mapping of a custom role. Built-in roles always
// have a mapping, so they are never created.
func (c *external) Create(ctx context.Context, mapping *v1alpha1.DevOpsPermissionMapping) (managed.ExternalCreation, error) {
	mapping.SetConditions(xpv1.Creating())

	params := &mapping.Spec.ForProvider

	_, resp, err := c.client.Create(ctx, params.Platform, iam.GenerateCreateDevOpsPermissionMappingOptions(params)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errCreateMapping)
	}

	meta.SetExternalName(mapping, params.Role)

	return managed.ExternalCreation{}, nil
}

// Update sets the permissions of the mapping to the desired set.
func (c *external) Update(ctx context.Context, mapping *v1alpha1.DevOpsPermissionMapping) (managed.ExternalUpdate, error) {
	params := &mapping.Spec.ForProvider

	_, resp, err := c.client.Update(ctx, params.Platform, params.Role, iam.GenerateUpdateDevOpsPermissionMappingOptions(params)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	return managed.ExternalUpdate{}, errors.Wrap(err, errUpdateMapping)
}

// Delete deletes the permission mapping of a custom role. The mapping of a
// built-in role is left unchanged.
func (c *external) Delete(ctx context.Context, mapping *v1alpha1.DevOpsPermissionMapping) (managed.ExternalDelete, error) {
	mapping.SetConditions(xpv1.Deleting())

	if mapping.Status.AtProvider.BaseRole {
		return managed.ExternalDelete{}, nil
	}

	resp, err := c.client.Delete(ctx, mapping.Spec.ForProvider.Platform, mapping.Spec.ForProvider.Role) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	// The client resends a DELETE after a transient failure, so a 404 can mean
	// an earlier attempt succeeded.
	if err != nil && !common.IsResponseNotFound(resp) {
		return managed.ExternalDelete{}, errors.Wrap(err, errDeleteMapping)
	}

	return managed.ExternalDelete{}, nil
}
