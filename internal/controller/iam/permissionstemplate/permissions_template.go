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
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"

	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// SetupGated adds a controller that reconciles PermissionsTemplate
// managed resources with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the PermissionsTemplate
// controller.
func newController() generic.Controller[*v1alpha1.PermissionsTemplate] {
	return generic.Controller[*v1alpha1.PermissionsTemplate]{
		GVK:    v1alpha1.PermissionsTemplateGroupVersionKind,
		Object: &v1alpha1.PermissionsTemplate{},
		List:   &v1alpha1.PermissionsTemplateList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.PermissionsTemplate] {
			return &external{client: iam.NewPermissionsTemplatesClient(config), cache: cache.ForConfig(config)}
		},
	}
}

// external implements the ExternalClient interface for
// PermissionsTemplate resources.
type external struct {
	generic.NopDisconnecter

	// client is used to interact with SonarQube PermissionsTemplate API
	client iam.PermissionsTemplatesClient
	// cache holds the template data shared between reconciles. The zero
	// value does not cache.
	cache cache.Scoped
}

// Create creates the PermissionsTemplate external resource using the
// SonarQube API, based on the desired state of the managed resource.
// It returns an ExternalCreation which may include connection details to be
// stored in a secret.
func (c *external) Create(ctx context.Context, permissionsTemplate *v1alpha1.PermissionsTemplate) (managed.ExternalCreation, error) {
	permissionsTemplate.SetConditions(xpv1.Creating())

	creationOptions := iam.GeneratePermissionsTemplateCreationOptions(&permissionsTemplate.Spec.ForProvider)

	createdTemplate, resp, err := c.client.CreateTemplate(ctx, creationOptions) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, "failed to create PermissionsTemplate")
	}

	meta.SetExternalName(permissionsTemplate, createdTemplate.PermissionTemplate.ID)

	return managed.ExternalCreation{}, nil
}

// Delete deletes the PermissionsTemplate external resource using the
// SonarQube API, based on the desired state of the managed resource.
// It returns an ExternalDelete which may include connection details to be
// stored in a secret.
func (c *external) Delete(ctx context.Context, permissionsTemplate *v1alpha1.PermissionsTemplate) (managed.ExternalDelete, error) {
	permissionsTemplate.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(permissionsTemplate)
	if externalName == "" {
		return managed.ExternalDelete{}, fmt.Errorf("external name is not set for PermissionsTemplate %s", permissionsTemplate.Name)
	}

	deleteOptions := iam.GeneratePermissionsTemplateDeleteOptions(externalName)
	resp, err := c.client.DeleteTemplate(ctx, deleteOptions) //nolint:bodyclose // closed via helpers.CloseBody

	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, "failed to delete PermissionsTemplate")
	}

	return managed.ExternalDelete{}, nil
}
