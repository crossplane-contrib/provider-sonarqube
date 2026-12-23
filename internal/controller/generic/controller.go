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

// Package generic provides the setup and connection logic shared by the
// controllers of the managed resources.
package generic

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	apisv1alpha1 "github.com/crossplane/provider-sonarqube/apis/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// ErrTrackPCUsage indicates ProviderConfig usage tracking failed.
	ErrTrackPCUsage = "cannot track ProviderConfig usage"
	// ErrGetPC indicates ProviderConfig retrieval failed.
	ErrGetPC = "cannot get ProviderConfig"
)

// Controller describes the controller of the managed resources of type T.
type Controller[T resource.ModernManaged] struct {
	// GVK is the group, version and kind of T.
	GVK schema.GroupVersionKind
	// Object is an empty T.
	Object T
	// List is an empty list of T.
	List resource.ManagedList
	// NewExternal returns an external client using config.
	NewExternal func(kube client.Client, config common.Config) managed.TypedExternalClient[T]
	// Options returns the reconciler options specific to the controller. It
	// may be nil.
	Options func(kube client.Client) []managed.ReconcilerOption
}

// SetupGated registers the setup of the controller with the gate of options.
// The registered callback panics if the setup fails.
func (c Controller[T]) SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	options.Gate.Register(func() {
		err := c.Setup(mgr, options)
		if err != nil {
			panic(errors.Wrapf(err, "cannot setup %s controller", c.GVK.Kind))
		}
	}, c.GVK)

	return nil
}

// Setup adds the controller to mgr.
func (c Controller[T]) Setup(mgr ctrl.Manager, options helpers.Options) error {
	name := managed.ControllerName(c.GVK.GroupKind().String())
	kube := mgr.GetClient()

	specific := []managed.ReconcilerOption{managed.WithTypedExternalConnector(c.Connector(kube))}
	if c.Options != nil {
		specific = append(specific, c.Options(kube)...)
	}

	err := helpers.AddMRStateRecorder(mgr, options, c.List)
	if err != nil {
		return err
	}

	reconciler := managed.NewReconciler(mgr, resource.ManagedKind(c.GVK), helpers.ReconcilerOptions(mgr, name, options, specific...)...)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(options.ForControllerRuntime()).
		WithEventFilter(resource.DesiredStateChanged()).
		For(c.Object).
		Complete(ratelimiter.NewReconciler(name, reconciler, options.GlobalRateLimiter))
}

// Connector returns a connector producing the external clients of the
// controller.
func (c Controller[T]) Connector(kube client.Client) managed.TypedExternalConnector[T] {
	return &connector[T]{
		kube:        kube,
		usage:       resource.NewProviderConfigUsageTracker(kube, &apisv1alpha1.ProviderConfigUsage{}),
		newExternal: c.NewExternal,
	}
}

// connector produces an external client when its Connect method is called.
type connector[T resource.ModernManaged] struct {
	kube        client.Client
	usage       *resource.ProviderConfigUsageTracker
	newExternal func(kube client.Client, config common.Config) managed.TypedExternalClient[T]
}

// Connect tracks the use of the ProviderConfig of the resource, and returns an
// external client using its credentials.
func (c *connector[T]) Connect(ctx context.Context, managedResource T) (managed.TypedExternalClient[T], error) {
	err := c.usage.Track(ctx, managedResource)
	if err != nil {
		return nil, errors.Wrap(err, ErrTrackPCUsage)
	}

	config, err := common.GetConfig(ctx, c.kube, managedResource)
	if err != nil {
		return nil, errors.Wrap(err, ErrGetPC)
	}

	if config == nil {
		return nil, errors.Wrap(errors.New("empty configuration returned"), ErrGetPC)
	}

	return c.newExternal(c.kube, *config), nil
}

// NopDisconnecter implements the Disconnect method of external clients that
// hold no connection of their own.
type NopDisconnecter struct{}

// Disconnect does nothing.
func (NopDisconnecter) Disconnect(_ context.Context) error {
	return nil
}
