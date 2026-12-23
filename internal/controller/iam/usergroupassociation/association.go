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

// Package usergroupassociation provides the controllers of the resources
// granting a group or user edit rights: QualityGateUsergroupAssociation and
// QualityProfileUsergroupAssociation.
package usergroupassociation

import (
	"context"
	stderrors "errors"
	"net/http"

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
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// grant is the edit right of a group or user on a Quality Gate or Quality
// Profile.
type grant struct {
	// subjectType is iam.SubjectTypeGroup or iam.SubjectTypeUser. It is
	// empty when the spec sets neither.
	subjectType string
	// subject is the name of the group or the login of the user.
	subject string
	// language is the language of the Quality Profile. It is empty for a
	// Quality Gate.
	language string
	// name is the name of the Quality Gate or Quality Profile.
	name string
}

// isGroup reports whether the subject is a group.
func (g grant) isGroup() bool {
	return g.subjectType == iam.SubjectTypeGroup
}

// newGrant returns the grant of a spec. groupName takes precedence over login.
func newGrant(groupName, login *string, language, name string) grant {
	switch {
	case ptr.Deref(groupName, "") != "":
		return grant{subjectType: iam.SubjectTypeGroup, subject: *groupName, language: language, name: name}
	case ptr.Deref(login, "") != "":
		return grant{subjectType: iam.SubjectTypeUser, subject: *login, language: language, name: name}
	default:
		return grant{}
	}
}

// kind describes how managed resources of type T map to grants, managed with
// a SonarQube client of type C.
type kind[T resource.ModernManaged, C any] struct {
	// gvk is the group, version and kind of T.
	gvk schema.GroupVersionKind
	// object is an empty T.
	object T
	// list is an empty list of T.
	list resource.ManagedList
	// newClient returns a SonarQube client using config.
	newClient func(config common.Config) C
	// desired returns the grant of the spec.
	desired func(association T) grant
	// externalName returns the external name of the grant of the spec.
	externalName func(association T) string
	// parse returns the grant identified by an external name.
	parse func(association T, externalName string) (grant, error)
	// observe looks up the grant and copies it to the status of the
	// resource. found is false when the subject is not selected, or when the
	// Quality Gate or Quality Profile does not exist.
	observe func(ctx context.Context, sonarClient C, scoped cache.Scoped, association T, observed grant) (found bool, err error)
	// upToDate reports whether the status of the resource matches its spec.
	upToDate func(association T) bool
	// add creates the grant.
	add func(ctx context.Context, sonarClient C, desired grant) (*http.Response, error)
	// remove deletes the grant.
	remove func(ctx context.Context, sonarClient C, observed grant) (*http.Response, error)
}

// SetupGated adds the controllers of every association kind with safe-start
// support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return stderrors.Join(
		qualityGate().controller().SetupGated(mgr, options),
		qualityProfile().controller().SetupGated(mgr, options),
	)
}

// controller returns the description of the controller of the kind.
func (k kind[T, C]) controller() generic.Controller[T] {
	return generic.Controller[T]{
		GVK:    k.gvk,
		Object: k.object,
		List:   k.list,
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[T] {
			return &external[T, C]{kind: k, client: k.newClient(config), cache: cache.ForConfig(config)}
		},
		Options: func(client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{managed.WithDeterministicExternalName(true)}
		},
	}
}

// external observes and manipulates the grants of one kind. It implements
// managed.TypedExternalClient.
type external[T resource.ModernManaged, C any] struct {
	generic.NopDisconnecter

	kind   kind[T, C]
	client C
	// cache holds the selections shared between reconciles. The zero value
	// does not cache.
	cache cache.Scoped
}

// Observe reports whether the grant exists and matches the spec.
func (c *external[T, C]) Observe(ctx context.Context, association T) (managed.ExternalObservation, error) {
	externalName := meta.GetExternalName(association)
	if externalName == "" {
		return managed.ExternalObservation{}, nil
	}

	// Crossplane defaults the external name to metadata.name before Create
	// runs, so an unparseable name means the resource does not exist yet. The
	// real name is set now because the reconciler persists it with the pending
	// annotation, before Create runs: an interrupted Create stays observable,
	// and its grant is revoked if the resource is then deleted.
	observed, err := c.kind.parse(association, externalName)
	if err != nil {
		meta.SetExternalName(association, c.kind.externalName(association))

		return managed.ExternalObservation{}, nil //nolint:nilerr // An unparseable external name means the association was not created yet.
	}

	found, err := c.kind.observe(ctx, c.client, c.cache, association, observed)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrapf(err, "cannot observe %s", c.kind.gvk.Kind)
	}

	if !found {
		return managed.ExternalObservation{}, nil
	}

	association.SetConditions(xpv1.Available())

	return managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: c.kind.upToDate(association)}, nil
}

// Create creates the grant and sets the external name of the resource.
func (c *external[T, C]) Create(ctx context.Context, association T) (managed.ExternalCreation, error) {
	association.SetConditions(xpv1.Creating())

	err := c.add(ctx, association)
	if err != nil {
		return managed.ExternalCreation{}, errors.Wrapf(err, "cannot create %s", c.kind.gvk.Kind)
	}

	meta.SetExternalName(association, c.kind.externalName(association))

	return managed.ExternalCreation{}, nil
}

// Update creates the grant of the spec again. Every field of the spec is
// immutable, so it only runs when the observed grant drifts.
func (c *external[T, C]) Update(ctx context.Context, association T) (managed.ExternalUpdate, error) {
	err := c.add(ctx, association)

	return managed.ExternalUpdate{}, errors.Wrapf(err, "cannot update %s", c.kind.gvk.Kind)
}

// Delete deletes the grant. It does nothing without an external name, or when
// the grant is already gone.
func (c *external[T, C]) Delete(ctx context.Context, association T) (managed.ExternalDelete, error) {
	association.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(association)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	observed, err := c.kind.parse(association, externalName)
	if err != nil {
		return managed.ExternalDelete{}, errors.Wrapf(err, "cannot delete %s", c.kind.gvk.Kind)
	}

	resp, err := c.kind.remove(ctx, c.client, observed) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	if common.IsResponseNotFound(resp) {
		return managed.ExternalDelete{}, nil
	}

	return managed.ExternalDelete{}, errors.Wrapf(err, "cannot delete %s", c.kind.gvk.Kind)
}

// add creates the grant of the spec. It returns an error if the spec sets
// neither a group nor a user.
func (c *external[T, C]) add(ctx context.Context, association T) error {
	desired := c.kind.desired(association)
	if desired.subjectType == "" {
		return errors.New("exactly one of groupName or login must be set")
	}

	resp, err := c.kind.add(ctx, c.client, desired) //nolint:bodyclose // closed via helpers.CloseBody
	helpers.CloseBody(resp)

	return err
}
