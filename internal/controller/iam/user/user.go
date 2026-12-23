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

package user

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// errExternalNameNotSet indicates external name is not set.
	errExternalNameNotSet = "external name is not set for User resource %s"
	// errNoUserID indicates created User has empty ID.
	errNoUserID = "created User has empty ID"

	// passwordKey is the password key for secrets.
	passwordKey = "password"
)

// SetupGated adds a controller that reconciles User managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the User controller.
func newController() generic.Controller[*v1alpha1.User] {
	return generic.Controller[*v1alpha1.User]{
		GVK:    v1alpha1.UserGroupVersionKind,
		Object: &v1alpha1.User{},
		List:   &v1alpha1.UserList{},
		NewExternal: func(kube client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.User] {
			return &external{
				kube:         kube,
				usersClient:  iam.NewUsersClient(config),
				groupsClient: iam.NewGroupsClient(config),
			}
		},
	}
}

// external implements the ExternalClient interface for User resources.
type external struct {
	generic.NopDisconnecter

	// kube is used to connect to the Kubernetes API and fetch secrets, such as the password for a local user.
	kube client.Client
	// usersClient is used to interact with the SonarQube API for user management.
	usersClient iam.UsersClient
	// groupsClient is used to interact with the SonarQube API for group management, which is necessary for reconciling user group memberships.
	groupsClient iam.GroupsClient
}

// Create is responsible for creating the external resource based on the
// desired state of the managed resource.
func (c *external) Create(ctx context.Context, userResource *v1alpha1.User) (managed.ExternalCreation, error) {
	result := managed.ExternalCreation{}

	userResource.Status.SetConditions(xpv1.Creating())

	password, err := c.passwordFromSecret(ctx, userResource)
	if err != nil {
		return result, err
	}

	created, resp, err := c.usersClient.Create(ctx, iam.GenerateCreateUserOptions(&userResource.Spec.ForProvider, password)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return result, errors.Wrap(err, "cannot create User")
	}

	if created == nil || created.Id == "" {
		return result, errors.Wrap(errors.New(errNoUserID), "cannot create User")
	}

	meta.SetExternalName(userResource, created.Id)

	if ptr.Deref(userResource.Spec.ForProvider.Local, false) && password != nil {
		result.ConnectionDetails = managed.ConnectionDetails{
			passwordKey: []byte(*password),
		}
	}

	return result, nil
}

// Delete is responsible for deleting the external resource when the
// managed resource is deleted.
func (c *external) Delete(ctx context.Context, userResource *v1alpha1.User) (managed.ExternalDelete, error) {
	userResource.Status.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(userResource)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	resp, err := c.usersClient.Deactivate(ctx, &sonar.UsersDeactivateOptionsV2{Id: externalName, Anonymize: ptr.Deref(userResource.Spec.ForProvider.Anonymize, false)}) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		if common.IsResponseNotFound(resp) {
			return managed.ExternalDelete{}, nil
		}

		return managed.ExternalDelete{}, errors.Wrap(err, "cannot delete User")
	}

	return managed.ExternalDelete{}, nil
}
