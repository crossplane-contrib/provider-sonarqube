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

package permissionstemplate

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	pkgerrors "github.com/pkg/errors"
	"k8s.io/utils/ptr"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// Update updates the PermissionsTemplate external resource using the
// SonarQube API, based on the desired state of the managed resource.
// It returns an ExternalUpdate which may include connection details
// to be stored in a secret.
func (c *external) Update(ctx context.Context, permissionsTemplate *v1alpha1.PermissionsTemplate) (managed.ExternalUpdate, error) {
	externalName := meta.GetExternalName(permissionsTemplate)
	if externalName == "" {
		return managed.ExternalUpdate{}, fmt.Errorf("external name is not set for PermissionsTemplate %s", permissionsTemplate.Name)
	}

	err := c.reconcilePermissionsTemplate(ctx, externalName, permissionsTemplate)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}

	permissionsTemplate.SetConditions(xpv1.ReconcileSuccess())

	return managed.ExternalUpdate{
		// Optionally return any details that may be required to connect to the
		// external resource. These will be stored as the connection secret.
		ConnectionDetails: managed.ConnectionDetails{},
	}, nil
}

// reconcilePermissionsTemplate applies all update operations needed
// to reach desired state.
func (c *external) reconcilePermissionsTemplate(ctx context.Context, templateID string, permissionsTemplate *v1alpha1.PermissionsTemplate) error {
	var (
		reconcileWaitGroup sync.WaitGroup
		aggregatedErrors   []error
		errorsMutex        sync.Mutex
	)

	reconcileTask := func(fn func() error, msg string) {
		reconcileWaitGroup.Go(func() {
			err := fn()
			if err != nil {
				errorsMutex.Lock()

				aggregatedErrors = append(aggregatedErrors, pkgerrors.Wrap(err, msg))

				errorsMutex.Unlock()
			}
		})
	}

	reconcileTask(func() error {
		return c.updateTemplateBaseFields(ctx, templateID, permissionsTemplate)
	}, "failed to update PermissionsTemplate")

	reconcileTask(func() error {
		return c.setTemplateAsDefaultIfNeeded(ctx, templateID, permissionsTemplate)
	}, "failed to set PermissionsTemplate as default")

	reconcileTask(func() error {
		return c.updatePermissionsTemplateUsers(ctx, templateID, permissionsTemplate.Spec.ForProvider.UserPermissions, &permissionsTemplate.Status.AtProvider.UserPermissions)
	}, "failed to update PermissionsTemplate users permissions")

	reconcileTask(func() error {
		return c.updatePermissionsTemplateGroups(ctx, templateID, permissionsTemplate.Spec.ForProvider.GroupPermissions, &permissionsTemplate.Status.AtProvider.GroupPermissions)
	}, "failed to update PermissionsTemplate groups permissions")

	reconcileTask(func() error {
		return c.updatePermissionsTemplateCreator(ctx, templateID, permissionsTemplate.Spec.ForProvider.CreatorPermissions, permissionsTemplate.Status.AtProvider.CreatorPermissions)
	}, "failed to update PermissionsTemplate creator permissions")

	reconcileWaitGroup.Wait()

	err := errors.Join(aggregatedErrors...)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to reconcile PermissionsTemplate")
	}

	return nil
}

// updateTemplateBaseFields updates mutable template metadata
// when drift is detected.
func (c *external) updateTemplateBaseFields(ctx context.Context, templateID string, permissionsTemplate *v1alpha1.PermissionsTemplate) error {
	// Avoid unnecessary API updates when the desired base fields already match the observed state.
	if iam.ArePermissionsTemplateBaseFieldsUpToDate(&permissionsTemplate.Spec.ForProvider, &permissionsTemplate.Status.AtProvider) {
		return nil
	}

	updateOptions := iam.GeneratePermissionsTemplateUpdateOptions(templateID, &permissionsTemplate.Spec.ForProvider)
	_, resp, err := c.client.UpdateTemplate(ctx, updateOptions) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return err
	}

	return nil
}

// setTemplateAsDefaultIfNeeded marks the template as default
// only when requested and not already default.
func (c *external) setTemplateAsDefaultIfNeeded(ctx context.Context, templateID string, permissionsTemplate *v1alpha1.PermissionsTemplate) error {
	if permissionsTemplate.Spec.ForProvider.Default == nil || !*permissionsTemplate.Spec.ForProvider.Default || permissionsTemplate.Status.AtProvider.Default {
		return nil
	}

	defaultOptions := iam.GeneratePermissionsTemplateSetAsDefaultOptions(templateID)
	resp, err := c.client.SetDefaultTemplate(ctx, defaultOptions) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if err != nil {
		return err
	}

	return nil
}

// applyTemplatePermissions calls addFn and removeFn concurrently with every
// permission to add and remove, and returns the joined errors.
func (c *external) applyTemplatePermissions(addPermissions, removePermissions []string, addFn, removeFn func(permission string) error) error {
	var (
		permissionsWaitGroup sync.WaitGroup
		aggregatedErrors     []error
		errorsMutex          sync.Mutex
	)

	apply := func(permissions []string, call func(permission string) error) {
		for _, permission := range permissions {
			permissionsWaitGroup.Go(func() {
				err := call(permission)
				if err != nil {
					errorsMutex.Lock()

					aggregatedErrors = append(aggregatedErrors, err)

					errorsMutex.Unlock()
				}
			})
		}
	}

	apply(addPermissions, addFn)
	apply(removePermissions, removeFn)
	permissionsWaitGroup.Wait()

	return errors.Join(aggregatedErrors...)
}

// subjectPermissions describes the permissions of the groups or users of a
// PermissionsTemplate.
type subjectPermissions struct {
	// label names the kind of subject in errors.
	label string
	// desired returns the permissions of a subject by index in the spec.
	desired func(index int) []string
	// observed returns the permissions of a subject by index in the
	// observation.
	observed func(index int) []string
	// add adds a permission to a subject.
	add func(subject, permission string) (*http.Response, error)
	// remove removes a permission from a subject.
	remove func(subject, permission string) (*http.Response, error)
}

// updatePermissionsTemplateGroups adds the group permissions that are only in
// the spec to a PermissionsTemplate, and removes the ones that are only in the
// observation. It does nothing when either is nil.
//
//nolint:dupl // Groups and users have the same shape, but bound to distinct API types.
func (c *external) updatePermissionsTemplateGroups(ctx context.Context, templateID string, spec *[]v1alpha1.PermissionsTemplateGroupParameters, observation *[]v1alpha1.PermissionsTemplateGroupObservation) error {
	if spec == nil || observation == nil {
		return nil
	}

	return c.updateSubjects(templateID, iam.CreatePermissionsTemplateGroupMapping(spec, observation), subjectPermissions{
		label: "group",
		desired: func(index int) []string {
			return ptr.Deref((*spec)[index].Permissions, nil)
		},
		observed: func(index int) []string {
			return (*observation)[index].Permissions
		},
		add: func(name, permission string) (*http.Response, error) {
			return c.client.AddGroupToTemplate(ctx, iam.GeneratePermissionsTemplateAddGroupPermissionOptions(templateID, name, permission))
		},
		remove: func(name, permission string) (*http.Response, error) {
			return c.client.RemoveGroupFromTemplate(ctx, iam.GeneratePermissionsTemplateRemoveGroupPermissionOptions(templateID, name, permission))
		},
	})
}

// updatePermissionsTemplateUsers adds the user permissions that are only in
// the spec to a PermissionsTemplate, and removes the ones that are only in the
// observation. It does nothing when either is nil.
//
//nolint:dupl // Groups and users have the same shape, but bound to distinct API types.
func (c *external) updatePermissionsTemplateUsers(ctx context.Context, templateID string, spec *[]v1alpha1.PermissionsTemplateUserParameters, observation *[]v1alpha1.PermissionsTemplateUserObservation) error {
	if spec == nil || observation == nil {
		return nil
	}

	return c.updateSubjects(templateID, iam.CreatePermissionsTemplateUserMapping(spec, observation), subjectPermissions{
		label: "user",
		desired: func(index int) []string {
			return ptr.Deref((*spec)[index].Permissions, nil)
		},
		observed: func(index int) []string {
			return (*observation)[index].Permissions
		},
		add: func(login, permission string) (*http.Response, error) {
			return c.client.AddUserToTemplate(ctx, iam.GeneratePermissionsTemplateAddUserPermissionOptions(templateID, login, permission))
		},
		remove: func(login, permission string) (*http.Response, error) {
			return c.client.RemoveUserFromTemplate(ctx, iam.GeneratePermissionsTemplateRemoveUserPermissionOptions(templateID, login, permission))
		},
	})
}

// updateSubjects adds and removes the permissions that differ between the spec
// and the observation of every subject, and returns the joined errors. mapping
// holds the indexes of each subject in the spec and in the observation, -1 when
// it is absent.
func (c *external) updateSubjects(templateID string, mapping map[string][2]int, permissions subjectPermissions) error {
	aggregatedErrors := make([]error, 0, len(mapping))

	for subject, indexes := range mapping {
		var desired, observed []string

		if indexes[0] >= 0 {
			desired = permissions.desired(indexes[0])
		}

		if indexes[1] >= 0 {
			observed = permissions.observed(indexes[1])
		}

		toAdd, toRemove := c.computePermissionsDiff(desired, observed)

		aggregatedErrors = append(aggregatedErrors, c.applyTemplatePermissions(
			toAdd,
			toRemove,
			func(permission string) error {
				resp, err := permissions.add(subject, permission) //nolint:bodyclose // closed via helpers.CloseBody
				helpers.CloseBody(resp)

				return pkgerrors.Wrapf(err, "failed to add permission %s to %s %s for PermissionsTemplate with id %s", permission, permissions.label, subject, templateID)
			},
			func(permission string) error {
				resp, err := permissions.remove(subject, permission) //nolint:bodyclose // closed via helpers.CloseBody
				helpers.CloseBody(resp)

				return pkgerrors.Wrapf(err, "failed to remove permission %s from %s %s for PermissionsTemplate with id %s", permission, permissions.label, subject, templateID)
			},
		))
	}

	return errors.Join(aggregatedErrors...)
}

// computePermissionsDiff computes the permissions to add and remove for a user
// based on the spec and observation.
// It returns two slices,
// one with the permissions to add and one with the permissions to remove.
func (c *external) computePermissionsDiff(specPermissions, obsPermissions []string) (permissionsToAdd, permissionsToRemove []string) {
	return helpers.StringSetDifference(specPermissions, obsPermissions),
		helpers.StringSetDifference(obsPermissions, specPermissions)
}

// updatePermissionsTemplateCreator updates the creator permissions of a
// PermissionsTemplate based on the difference between the spec and
// the observation. It adds the permissions that are in the spec but not in the
// observation, and removes the permissions that are in the observation but not
// in the spec. It returns an error if any occurred during the update.
func (c *external) updatePermissionsTemplateCreator(ctx context.Context, templateID string, spec *[]string, observation []string) error {
	if spec == nil {
		return nil
	}

	permissionsToAdd, permissionsToRemove := c.computePermissionsDiff(*spec, observation)

	return c.applyTemplatePermissions(
		permissionsToAdd,
		permissionsToRemove,
		func(permission string) error {
			addOptions := iam.GeneratePermissionsTemplateAddCreatorPermissionOptions(templateID, permission)
			resp, err := c.client.AddProjectCreatorToTemplate(ctx, addOptions) //nolint:bodyclose // closed via helpers.CloseBody
			helpers.CloseBody(resp)

			if err != nil {
				return pkgerrors.Wrapf(err, "failed to add creator permission %s to PermissionsTemplate with id %s", permission, templateID)
			}

			return nil
		},
		func(permission string) error {
			removeOptions := iam.GeneratePermissionsTemplateRemoveCreatorPermissionOptions(templateID, permission)
			resp, err := c.client.RemoveProjectCreatorFromTemplate(ctx, removeOptions) //nolint:bodyclose // closed via helpers.CloseBody
			helpers.CloseBody(resp)

			if err != nil {
				return pkgerrors.Wrapf(err, "failed to remove creator permission %s from PermissionsTemplate with id %s", permission, templateID)
			}

			return nil
		},
	)
}
