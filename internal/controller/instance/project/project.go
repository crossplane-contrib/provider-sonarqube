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

package project

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"

	stderrors "errors"

	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	v1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
	"github.com/crossplane/provider-sonarqube/internal/controller/generic"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// SetupGated adds a controller that reconciles Project managed
// resources with safe-start support.
func SetupGated(mgr ctrl.Manager, options helpers.Options) error {
	return newController().SetupGated(mgr, options)
}

// newController returns the description of the Project controller.
func newController() generic.Controller[*v1alpha1.Project] {
	return generic.Controller[*v1alpha1.Project]{
		GVK:    v1alpha1.ProjectGroupVersionKind,
		Object: &v1alpha1.Project{},
		List:   &v1alpha1.ProjectList{},
		NewExternal: func(_ client.Client, config common.Config) managed.TypedExternalClient[*v1alpha1.Project] {
			return &external{
				projectsClient:              instance.NewProjectsClient(config),
				projectLinksClient:          instance.NewProjectLinksClient(config),
				projectBranchesClient:       instance.NewProjectBranchesClient(config),
				projectNewCodePeriodsClient: instance.NewNewCodePeriodsClient(config),
				qualityGatesClient:          instance.NewQualityGatesClient(config),
				qualityProfilesClient:       instance.NewQualityProfilesClient(config),
				projectTagsClient:           instance.NewProjectTagsClient(config),
				almSettingsClient:           integration.NewALMSettingsClient(config),
			}
		},
		Options: func(kube client.Client) []managed.ReconcilerOption {
			return []managed.ReconcilerOption{
				helpers.WithSpecExternalName(kube, func(mg *v1alpha1.Project) string {
					return mg.Spec.ForProvider.Key
				}),
			}
		},
	}
}

// external implements the ExternalClient interface for Project resources.
type external struct {
	generic.NopDisconnecter

	// projectsClient is used to interact with SonarQube Projects API
	projectsClient instance.ProjectsClient
	// projectLinksClient is used to interact with SonarQube Project Links API
	projectLinksClient instance.ProjectLinksClient
	// projectBranchesClient is used to interact with SonarQube Project Branches API
	projectBranchesClient instance.ProjectBranchesClient
	// projectNewCodePeriodsClient is used to interact with SonarQube Project New Code Periods API
	projectNewCodePeriodsClient instance.NewCodePeriodsClient
	// qualityGatesClient is used to interact with SonarQube Quality Gates API
	qualityGatesClient instance.QualityGatesClient
	// qualityProfilesClient is used to interact with SonarQube Quality Profiles API
	qualityProfilesClient instance.QualityProfilesClient
	// projectTagsClient is used to interact with SonarQube Project Tags API
	projectTagsClient instance.ProjectTagsClient
	// almSettingsClient is used to interact with SonarQube ALM Settings API
	almSettingsClient integration.ALMSettingsClient
}

// observeResult holds the results of all concurrent observation API calls.
type observeResult struct {
	branches             map[string]v1alpha1.ProjectBranchObservation
	mainBranch           string
	links                map[string]v1alpha1.ProjectLinkObservation
	projectNewCodePeriod v1alpha1.ProjectNewCodePeriodObservation
	branchNewCodePeriods map[string]v1alpha1.ProjectNewCodePeriodObservation
	qualityGateName      string
	qualityProfiles      map[string]v1alpha1.ProjectQualityProfileObservation
	almBinding           *v1alpha1.ProjectALMBindingObservation
	containsAiCode       *bool
	errors               []error
}

// Observe observes the external resource and updates the managed
// resource's status with the observed state of the external resource.
func (c *external) Observe(ctx context.Context, project *v1alpha1.Project) (managed.ExternalObservation, error) {
	externalName := meta.GetExternalName(project)
	if externalName == "" {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Check if the Project exists in SonarQube and update the observation with the project details if it exists.
	exists, err := c.observeProjectExistence(ctx, externalName, &project.Status.AtProvider)
	if err != nil {
		return managed.ExternalObservation{}, errors.Wrap(err, "cannot observe Project existence")
	}

	if !exists {
		return managed.ExternalObservation{
			ResourceExists: false,
		}, nil
	}

	// Make all observation API calls concurrently, collecting results safely.
	// The AI code flag is only read when managed, as the endpoint does not exist
	// in SonarQube Community Build. It is skipped during deletion so that an
	// unsupported edition cannot block it.
	observeAiCode := project.Spec.ForProvider.ContainsAiCode != nil && !meta.WasDeleted(project)
	result := c.observeProjectDetails(ctx, externalName, project.Status.AtProvider.Uuid, observeAiCode)

	// Safely populate observation from collected results (single-threaded)
	c.applyObserveResult(&project.Status.AtProvider, &result)

	if len(result.errors) > 0 {
		return managed.ExternalObservation{
			ResourceExists: true,
		}, stderrors.Join(result.errors...)
	}

	// Mark the managed resource as available now that the external resource exists and has been observed.
	project.Status.SetConditions(xpv1.Available())

	former := project.Spec.ForProvider.DeepCopy()

	instance.LateInitializeProject(&project.Spec.ForProvider, &project.Status.AtProvider)

	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        instance.IsProjectUpToDate(&project.Spec.ForProvider, &project.Status.AtProvider),
		ResourceLateInitialized: instance.IsProjectLateInitialized(former, &project.Spec.ForProvider),
	}, nil
}

// Create creates the project in SonarQube using the SonarQube API client.
func (c *external) Create(ctx context.Context, project *v1alpha1.Project) (managed.ExternalCreation, error) {
	project.SetConditions(xpv1.Creating())

	// Create the SonarQube Project using the SonarQube API client
	createdProject, resp, err := c.projectsClient.Create(ctx, instance.GenerateProjectsCreateOptions(project.Spec.ForProvider)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalCreation{}, errors.Wrap(err, "cannot create Project")
	}

	meta.SetExternalName(project, createdProject.Project.Key)

	// After creating the project, we need to update the links, branches and new code periods of the project to match the desired state in the spec.
	// We will perform these updates in the Update method since the Create method is only responsible for creating the project and not updating it.

	return managed.ExternalCreation{}, nil
}

// Update will update the external resource if it exists and is not up to date.
func (c *external) Update(ctx context.Context, project *v1alpha1.Project) (managed.ExternalUpdate, error) {
	projectKey := meta.GetExternalName(project)
	if projectKey == "" {
		return managed.ExternalUpdate{}, errors.New("external name is not set for the Project")
	}

	allErrors := c.updateProjectConcurrently(ctx, project, projectKey, project.Status.AtProvider.Uuid)

	if len(allErrors) > 0 {
		return managed.ExternalUpdate{}, stderrors.Join(allErrors...)
	}

	return managed.ExternalUpdate{
		ConnectionDetails: managed.ConnectionDetails{},
	}, nil
}

// Delete will delete the external resource if it exists.
func (c *external) Delete(ctx context.Context, project *v1alpha1.Project) (managed.ExternalDelete, error) {
	externalName := meta.GetExternalName(project)
	if externalName == "" {
		// External name is not set, so we cannot delete the resource in SonarQube.
		// However, we can consider the resource deleted since it does not exist in SonarQube.
		return managed.ExternalDelete{}, nil
	}

	project.SetConditions(xpv1.Deleting())

	// Delete the SonarQube Project using the SonarQube API client
	resp, err := c.projectsClient.Delete(ctx, instance.GenerateProjectDeleteOptions(externalName)) //nolint:bodyclose // closed via helpers.CloseBody
	defer helpers.CloseBody(resp)

	if err != nil {
		return managed.ExternalDelete{}, errors.Wrap(err, "cannot delete Project")
	}

	return managed.ExternalDelete{}, nil
}
