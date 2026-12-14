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

// Package cases lists, for every managed resource kind that late-initializes
// its spec, the functions its controller's Observe uses, wired exactly as the
// controller wires them.
package cases

import (
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	iamv1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	instancev1alpha1 "github.com/crossplane/provider-sonarqube/apis/instance/v1alpha1"
	integrationv1alpha1 "github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/clients/integration"
)

// Resource describes how the Observe of one kind late-initializes its spec S
// from its observation O.
type Resource[S, O any] struct {
	// Kind is the managed resource kind.
	Kind string
	// LateInitialize fills the spec from the observation, as Observe does.
	LateInitialize func(spec *S, observation *O)
	// Detect is the value Observe reports as ResourceLateInitialized, given
	// the spec before and after LateInitialize.
	Detect func(before, after *S) bool
	// UpToDate is the value Observe reports as ResourceUpToDate, computed
	// from the late-initialized spec. Nil when it depends on more than the
	// spec and the observation (credentials, saved secrets).
	UpToDate func(spec *S, observation *O) bool
	// Overwrites lists the spec paths LateInitialize is designed to
	// overwrite even when set, in cmp path notation.
	Overwrites []string
}

// Case is a Resource with its type parameters erased.
type Case interface {
	// Name returns the kind of the resource.
	Name() string
}

// Name returns the kind of the resource.
func (r Resource[S, O]) Name() string { return r.Kind }

// All returns the resources of every kind that late-initializes its spec.
func All() []Case {
	return []Case{
		// instance
		Resource[instancev1alpha1.DashboardParameters, instancev1alpha1.DashboardObservation]{
			Kind:           "Dashboard",
			LateInitialize: instance.LateInitializeDashboard,
			Detect:         instance.IsDashboardLateInitialized,
			UpToDate:       instance.IsDashboardUpToDate,
		},
		Resource[instancev1alpha1.EmailConfigurationParameters, instancev1alpha1.EmailConfigurationObservation]{
			Kind:           "EmailConfiguration",
			LateInitialize: instance.LateInitializeEmailConfiguration,
			Detect:         instance.IsEmailConfigurationLateInitialized,
		},
		Resource[instancev1alpha1.LicenseParameters, instancev1alpha1.LicenseObservation]{
			Kind:           "License",
			LateInitialize: instance.LateInitializeLicense,
			Detect:         instance.IsLicenseLateInitialized,
		},
		Resource[instancev1alpha1.PluginParameters, instancev1alpha1.PluginObservation]{
			Kind:           "Plugin",
			LateInitialize: instance.LateInitializePlugin,
			Detect:         instance.IsPluginLateInitialized,
			UpToDate:       instance.IsPluginUpToDate,
		},
		Resource[instancev1alpha1.PortfolioParameters, instancev1alpha1.PortfolioObservation]{
			Kind:           "Portfolio",
			LateInitialize: instance.LateInitializePortfolio,
			Detect:         instance.IsPortfolioLateInitialized,
			UpToDate:       instance.IsPortfolioUpToDate,
		},
		Resource[instancev1alpha1.ProjectParameters, instancev1alpha1.ProjectObservation]{
			Kind:           "Project",
			LateInitialize: instance.LateInitializeProject,
			Detect:         instance.IsProjectLateInitialized,
			UpToDate:       instance.IsProjectUpToDate,
		},
		Resource[instancev1alpha1.QualityGateParameters, instancev1alpha1.QualityGateObservation]{
			Kind:           "QualityGate",
			LateInitialize: instance.LateInitializeQualityGate,
			Detect: func(before, after *instancev1alpha1.QualityGateParameters) bool {
				return !cmp.Equal(before, after, cmpopts.IgnoreFields(instancev1alpha1.QualityGateParameters{}, "Conditions")) ||
					instance.WereQualityGateConditionsLateInitialized(before.Conditions, after.Conditions)
			},
			UpToDate: func(spec *instancev1alpha1.QualityGateParameters, observation *instancev1alpha1.QualityGateObservation) bool {
				associations := instance.GenerateQualityGateConditionsAssociation(spec.Conditions, observation.Conditions)

				return instance.IsQualityGateUpToDate(spec, observation, associations)
			},
			// A condition ID that no longer exists in SonarQube is replaced
			// by the ID of the matching condition.
			Overwrites: []string{"Conditions.Id"},
		},
		Resource[instancev1alpha1.QualityProfileParameters, instancev1alpha1.QualityProfileObservation]{
			Kind: "QualityProfile",
			LateInitialize: func(spec *instancev1alpha1.QualityProfileParameters, observation *instancev1alpha1.QualityProfileObservation) {
				associations := instance.GenerateQualityProfileRulesAssociation(spec.Rules, observation.Rules)
				instance.LateInitializeQualityProfile(spec, observation, associations)
			},
			Detect: func(before, after *instancev1alpha1.QualityProfileParameters) bool {
				return !cmp.Equal(before, after, cmpopts.IgnoreFields(instancev1alpha1.QualityProfileParameters{}, "Rules")) ||
					instance.WereQualityProfileRulesLateInitialized(before.Rules, after.Rules)
			},
			UpToDate: func(spec *instancev1alpha1.QualityProfileParameters, observation *instancev1alpha1.QualityProfileObservation) bool {
				associations := instance.GenerateQualityProfileRulesAssociation(spec.Rules, observation.Rules)

				return instance.IsQualityProfileUpToDate(spec, observation, associations)
			},
		},
		Resource[instancev1alpha1.RemediationAgentScheduleParameters, instancev1alpha1.RemediationAgentScheduleObservation]{
			Kind:           "RemediationAgentSchedule",
			LateInitialize: instance.LateInitializeRemediationAgentSchedule,
			Detect:         instance.IsRemediationAgentScheduleLateInitialized,
			UpToDate:       instance.IsRemediationAgentScheduleUpToDate,
		},
		Resource[instancev1alpha1.RuleParameters, instancev1alpha1.RuleObservation]{
			Kind:           "Rule",
			LateInitialize: instance.LateInitializeRule,
			Detect:         instance.IsRuleLateInitialized,
			UpToDate:       instance.IsRuleUpToDate,
		},
		Resource[instancev1alpha1.SCALicenseProfileParameters, instancev1alpha1.SCALicenseProfileObservation]{
			Kind:           "SCALicenseProfile",
			LateInitialize: instance.LateInitializeSCALicenseProfile,
			Detect:         instance.IsSCALicenseProfileLateInitialized,
			UpToDate:       instance.IsSCALicenseProfileUpToDate,
		},
		// iam
		Resource[iamv1alpha1.GroupParameters, iamv1alpha1.GroupObservation]{
			Kind:           "Group",
			LateInitialize: iam.LateInitializeGroup,
			Detect:         iam.IsGroupLateInitialized,
			UpToDate:       iam.IsGroupUpToDate,
		},
		Resource[iamv1alpha1.PermissionsParameters, iamv1alpha1.PermissionsObservation]{
			Kind:           "Permissions",
			LateInitialize: iam.LateInitializePermissions,
			Detect:         iam.IsPermissionsLateInitialized,
			UpToDate:       iam.IsPermissionsUpToDate,
		},
		Resource[iamv1alpha1.PermissionsTemplateParameters, iamv1alpha1.PermissionsTemplateObservation]{
			Kind:           "PermissionsTemplate",
			LateInitialize: iam.LateInitializePermissionsTemplate,
			Detect:         iam.IsPermissionsTemplateLateInitialized,
			UpToDate:       iam.IsPermissionsTemplateUpToDate,
		},
		Resource[iamv1alpha1.UserParameters, iamv1alpha1.UserObservation]{
			Kind:           "User",
			LateInitialize: iam.LateInitializeUser,
			Detect:         iam.IsUserLateInitialized,
			UpToDate:       iam.IsUserUpToDate,
		},
		Resource[iamv1alpha1.UserTokenParameters, iamv1alpha1.UserTokenObservation]{
			Kind:           "UserToken",
			LateInitialize: iam.LateInitializeUserToken,
			Detect:         iam.IsUserTokenLateInitialized,
			UpToDate:       iam.IsUserTokenUpToDate,
		},
		// integration
		Resource[integrationv1alpha1.ALMAzureParameters, integrationv1alpha1.ALMAzureObservation]{
			Kind:           "ALMAzure",
			LateInitialize: integration.LateInitializeALMAzure,
			Detect:         integration.IsALMAzureLateInitialized,
		},
		Resource[integrationv1alpha1.ALMBitbucketParameters, integrationv1alpha1.ALMBitbucketObservation]{
			Kind:           "ALMBitbucket",
			LateInitialize: integration.LateInitializeALMBitbucket,
			Detect:         integration.IsALMBitbucketLateInitialized,
		},
		Resource[integrationv1alpha1.ALMBitbucketCloudParameters, integrationv1alpha1.ALMBitbucketCloudObservation]{
			Kind:           "ALMBitbucketCloud",
			LateInitialize: integration.LateInitializeALMBitbucketCloud,
			Detect:         integration.IsALMBitbucketCloudLateInitialized,
		},
		Resource[integrationv1alpha1.ALMGitHubParameters, integrationv1alpha1.ALMGitHubObservation]{
			Kind:           "ALMGitHub",
			LateInitialize: integration.LateInitializeALMGitHub,
			Detect:         integration.IsALMGitHubLateInitialized,
		},
		Resource[integrationv1alpha1.ALMGitLabParameters, integrationv1alpha1.ALMGitLabObservation]{
			Kind:           "ALMGitLab",
			LateInitialize: integration.LateInitializeALMGitLab,
			Detect:         integration.IsALMGitLabLateInitialized,
		},
		Resource[integrationv1alpha1.GitHubConfigurationParameters, integrationv1alpha1.GitHubConfigurationObservation]{
			Kind:           "GitHubConfiguration",
			LateInitialize: integration.LateInitializeGitHubConfiguration,
			Detect:         integration.IsGitHubConfigurationLateInitialized,
		},
		Resource[integrationv1alpha1.GitLabConfigurationParameters, integrationv1alpha1.GitLabConfigurationObservation]{
			Kind:           "GitLabConfiguration",
			LateInitialize: integration.LateInitializeGitLabConfiguration,
			Detect:         integration.IsGitLabConfigurationLateInitialized,
		},
		jiraOrganizationBinding(),
		Resource[integrationv1alpha1.WebhookParameters, integrationv1alpha1.WebhookObservation]{
			Kind:           "Webhook",
			LateInitialize: integration.LateInitializeWebhook,
			Detect:         integration.IsWebhookLateInitialized,
		},
	}
}

// jiraOrganizationBinding returns the JiraOrganizationBinding resource,
// whose LateInitialize reports itself whether it changed the spec.
func jiraOrganizationBinding() Case {
	var reported bool

	return Resource[integrationv1alpha1.JiraOrganizationBindingParameters, integrationv1alpha1.JiraOrganizationBindingObservation]{
		Kind: "JiraOrganizationBinding",
		LateInitialize: func(spec *integrationv1alpha1.JiraOrganizationBindingParameters, observation *integrationv1alpha1.JiraOrganizationBindingObservation) {
			reported = integration.LateInitializeJiraOrganizationBinding(spec, observation)
		},
		Detect:   func(_, _ *integrationv1alpha1.JiraOrganizationBindingParameters) bool { return reported },
		UpToDate: integration.IsJiraOrganizationBindingUpToDate,
	}
}
