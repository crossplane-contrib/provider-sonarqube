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

// Package rule provides a controller for Rule resources.
package rule

import (
	"context"
	"net/http"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"

	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// SetupGated adds a controller that reconciles Rule managed
// resources with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the Rule controller.
func newController() generic.Controller[*v1alpha1.Rule] {
	return generic.Controller[*v1alpha1.Rule]{
		GVK:    v1alpha1.RuleGroupVersionKind,
		Object: &v1alpha1.Rule{},
		List:   &v1alpha1.RuleList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.Rule] {
			return &external{rulesClient: instance.NewRulesClient(config)}
		},
	}
}

// external implements the managed.TypedExternalClient interface for Rule
// resources.
type external struct {
	generic.NopDisconnecter

	// rulesClient is used to interact with SonarQube Rules API
	rulesClient instance.RulesClient
}

// Observe observes the external resource and returns an ExternalObservation.
func (c *external) Observe(ctx context.Context, rule *v1alpha1.Rule) (managed.ExternalObservation, error) {
	// Retrieve the external name, which is the identifier of the SonarQube Rule
	externalName := meta.GetExternalName(rule)
	if externalName == "" {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Retrieve the SonarQube Rule using the external name
	ruleShow, resp, err := c.rulesClient.Show(ctx, instance.GenerateRuleGetOptions(externalName)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		if resp == nil {
			return managed.ExternalObservation{}, errors.Wrap(err, "failed to get SonarQube Rule: no response received")
		}

		switch resp.StatusCode {
		// Not found means the resource does not exist, and bad request likely means the external name is invalid, so we can treat both as non-existent resource
		case http.StatusNotFound, http.StatusBadRequest:
			return managed.ExternalObservation{
				ResourceExists: false,
			}, nil
		default:
			return managed.ExternalObservation{}, errors.Wrap(err, "failed to get SonarQube Rule")
		}
	}

	// SonarQube may still return a rule entry after deletion with status REMOVED.
	// Treat it as non-existent so Crossplane can finalize deletion.
	if ruleShow != nil && ruleShow.Rule.Status == sonar.RuleStatusRemoved {
		return managed.ExternalObservation{ResourceExists: false}, nil
	}

	rule.Status.AtProvider = instance.GenerateRuleObservation(ruleShow)
	rule.Status.SetConditions(xpv1.Available())

	before := rule.Spec.ForProvider.DeepCopy()
	instance.LateInitializeRule(&rule.Spec.ForProvider, &rule.Status.AtProvider)

	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        instance.IsRuleUpToDate(&rule.Spec.ForProvider, &rule.Status.AtProvider),
		ResourceLateInitialized: instance.IsRuleLateInitialized(before, &rule.Spec.ForProvider),
		ConnectionDetails:       managed.ConnectionDetails{},
	}, nil
}

// Create creates the external resource based on the desired state of
// the managed resource.
func (c *external) Create(ctx context.Context, rule *v1alpha1.Rule) (managed.ExternalCreation, error) {
	rule.Status.SetConditions(xpv1.Creating())

	ruleCreateOption := instance.GenerateRuleCreateOptions(&rule.Spec.ForProvider)

	createdRule, resp, err := c.rulesClient.Create(ctx, ruleCreateOption) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, "failed to create SonarQube Rule")
	}

	meta.SetExternalName(rule, createdRule.Rule.Key)

	return managed.ExternalCreation{
		ConnectionDetails: managed.ConnectionDetails{},
	}, nil
}

// Update updates the external resource to reflect the desired state of
// the managed resource.
func (c *external) Update(ctx context.Context, rule *v1alpha1.Rule) (managed.ExternalUpdate, error) {
	// Use external name as the identifier to update the resource
	externalName := meta.GetExternalName(rule)
	if externalName == "" {
		return managed.ExternalUpdate{}, errors.New("cannot update SonarQube Rule without external name")
	}

	ruleUpdateOptions := instance.GenerateRuleUpdateOptions(externalName, &rule.Spec.ForProvider)

	_, resp, err := c.rulesClient.Update(ctx, ruleUpdateOptions) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalUpdate{}, errors.Wrap(err, "failed to update SonarQube Rule")
	}

	return managed.ExternalUpdate{
		ConnectionDetails: managed.ConnectionDetails{},
	}, nil
}

// Delete deletes the external resource if it exists.
func (c *external) Delete(ctx context.Context, rule *v1alpha1.Rule) (managed.ExternalDelete, error) {
	rule.Status.SetConditions(xpv1.Deleting())

	// Use external name as the identifier to delete the resource
	externalName := meta.GetExternalName(rule)
	if externalName == "" {
		return managed.ExternalDelete{}, nil
	}

	resp, err := c.rulesClient.Delete(ctx, instance.GenerateRuleDeleteOptions(externalName)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		if resp == nil {
			return managed.ExternalDelete{}, errors.Wrap(err, "failed to delete SonarQube Rule: no response received")
		}

		switch resp.StatusCode {
		// Not found means the resource does not exist, and bad request likely means the external name is invalid, so we can treat both as non-existent resource and consider it deleted
		case http.StatusNotFound, http.StatusBadRequest:
			meta.SetExternalName(rule, "")

			return managed.ExternalDelete{}, nil
		default:
			return managed.ExternalDelete{}, errors.Wrap(err, "failed to delete SonarQube Rule")
		}
	}

	meta.SetExternalName(rule, "")

	return managed.ExternalDelete{}, nil
}
