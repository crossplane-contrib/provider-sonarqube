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

// Package plugin provides a controller for Plugin resources.
package plugin

import (
	"context"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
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

const (
	// errObservePlugin indicates plugin observation from SonarQube failed.
	errObservePlugin = "cannot observe SonarQube Plugin"
	// errInstallPlugin indicates plugin installation in SonarQube failed.
	errInstallPlugin = "cannot install SonarQube Plugin"
	// errUninstallPlugin indicates plugin removal from SonarQube failed.
	errUninstallPlugin = "cannot uninstall SonarQube Plugin"
	// errCancelPluginInstall indicates cancelling a pending installation
	// failed.
	errCancelPluginInstall = "cannot cancel the pending installation of SonarQube Plugin"
	// errPluginInstallNotCancellable is returned when deleting a plugin whose
	// installation is pending alongside other plugin operations.
	errPluginInstallNotCancellable = "the installation of SonarQube Plugin %s is pending a SonarQube restart alongside other plugin operations, and SonarQube can only cancel them all together: restart SonarQube or resolve the other pending operations"
)

// SetupGated adds a controller that reconciles Plugin managed resources
// with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the Plugin controller.
func newController() generic.Controller[*v1alpha1.Plugin] {
	return generic.Controller[*v1alpha1.Plugin]{
		GVK:    v1alpha1.PluginGroupVersionKind,
		Object: &v1alpha1.Plugin{},
		List:   &v1alpha1.PluginList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.Plugin] {
			return &external{client: instance.NewPluginsClient(config)}
		},
		Options: func(kube client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{
				helpers.WithSpecExternalName(kube, func(mg *v1alpha1.Plugin) string {
					return mg.Spec.ForProvider.Key
				}),
			}
		},
	}
}

// external implements the ExternalClient interface for Plugin resources.
type external struct {
	generic.NopDisconnecter

	// client interacts with the SonarQube Plugins API.
	client instance.PluginsClient
}

// Create installs the plugin in SonarQube and sets the external name to
// the plugin key.
func (c *external) Create(ctx context.Context, managedPlugin *v1alpha1.Plugin) (managed.ExternalCreation, error) {
	managedPlugin.Status.SetConditions(xpv1.Creating())

	resp, err := c.client.Install(ctx, &sonar.PluginsInstallOptions{Key: managedPlugin.Spec.ForProvider.Key}) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, errInstallPlugin)
	}

	meta.SetExternalName(managedPlugin, managedPlugin.Spec.ForProvider.Key)

	return managed.ExternalCreation{ConnectionDetails: managed.ConnectionDetails{}}, nil
}

// Update upgrades the plugin in SonarQube. If the upgrade is already
// queued (pending a restart), the Update call is skipped to avoid
// re-queuing the same operation.
func (c *external) Update(ctx context.Context, plugin *v1alpha1.Plugin) (managed.ExternalUpdate, error) {
	externalName := meta.GetExternalName(plugin)
	if externalName == "" {
		return managed.ExternalUpdate{}, errors.New("cannot update SonarQube Plugin without external name")
	}

	pendingList, pendingResp, err := c.client.Pending(ctx) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(pendingResp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, "cannot update SonarQube Plugin")
	}

	if instance.IsPluginPendingUpdate(pendingList, externalName) {
		return managed.ExternalUpdate{ConnectionDetails: managed.ConnectionDetails{}}, nil
	}

	resp, err := c.client.Update(ctx, &sonar.PluginsUpdateOptions{Key: externalName}) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, "cannot update SonarQube Plugin")
	}

	return managed.ExternalUpdate{ConnectionDetails: managed.ConnectionDetails{}}, nil
}

// Delete uninstalls the plugin from SonarQube. If the removal is already
// queued (pending a restart), the Uninstall call is skipped to avoid
// re-queuing the same operation. A plugin whose installation is still
// pending is not installed yet, so it cannot be uninstalled: its installation
// is cancelled instead. SonarQube can only cancel every pending operation at
// once, so this is only done when no other plugin operation is pending.
func (c *external) Delete(ctx context.Context, managedPlugin *v1alpha1.Plugin) (managed.ExternalDelete, error) {
	managedPlugin.Status.SetConditions(xpv1.Deleting())

	externalName := meta.GetExternalName(managedPlugin)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	pendingList, pendingResp, err := c.client.Pending(ctx) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(pendingResp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errUninstallPlugin)
	}

	if instance.IsPluginPendingRemoval(pendingList, externalName) {
		return managed.ExternalDelete{}, nil
	}

	if instance.FindPendingInstallPlugin(pendingList, externalName) != nil {
		return managed.ExternalDelete{}, c.cancelPendingInstall(ctx, pendingList, externalName)
	}

	resp, err := c.client.Uninstall(ctx, &sonar.PluginsUninstallOptions{Key: externalName}) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, errUninstallPlugin)
	}

	return managed.ExternalDelete{}, nil
}

// cancelPendingInstall cancels the pending installation of the plugin with
// the given key, provided it is the only pending plugin operation.
func (c *external) cancelPendingInstall(ctx context.Context, pendingList *sonar.PluginsPending, key string) error {
	if !instance.IsOnlyPendingInstall(pendingList, key) {
		return errors.Errorf(errPluginInstallNotCancellable, key)
	}

	resp, err := c.client.CancelAll(ctx) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	return errors.Wrap(err, errCancelPluginInstall)
}
