//go:build e2e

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

package e2e

import (
	"context"
	"errors"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// errEmptyResponse is returned by the fetch helpers when SonarQube answers
// without error but with an empty body.
var errEmptyResponse = errors.New("empty response from SonarQube")

// FetchGroup returns the SonarQube group with the given ID, or (nil, nil)
// if no such group exists. Use the resource's external-name annotation -
// the provider stores the SonarQube-assigned ID there - as the lookup key.
func (f *Framework) FetchGroup(ctx context.Context, id string) (*sonar.AuthorizationsGroup, error) {
	g, resp, err := f.Sonar.V2.Authorizations.GetGroup(ctx, id)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

// FindGroupByName returns the unique SonarQube group whose name exactly
// matches name, or (nil, nil) if no such group exists. Useful when the
// resource's external-name has not been observed yet (e.g. during creation
// failures), since SonarQube exposes search by name but Fetch requires ID.
func (f *Framework) FindGroupByName(ctx context.Context, name string) (*sonar.AuthorizationsGroup, error) {
	res, resp, err := f.Sonar.V2.Authorizations.SearchGroups(ctx, &sonar.AuthorizationsSearchGroupsOptions{Query: name})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Groups {
		if res.Groups[i].Name == name {
			return &res.Groups[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional: no match is not an error condition for assertions
}

// FindProjectByKey returns the SonarQube project component with the given
// key, or (nil, nil) if no such project exists.
func (f *Framework) FindProjectByKey(ctx context.Context, key string) (*sonar.ProjectSearchComponent, error) {
	res, resp, err := f.Sonar.Projects.Search(ctx, &sonar.ProjectsSearchOptions{Projects: []string{key}})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Components {
		if res.Components[i].Key == key {
			return &res.Components[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// FetchProjectContainsAiCode reports whether the project with the given key
// is flagged as containing AI code. The endpoint does not exist in SonarQube
// Community Build.
func (f *Framework) FetchProjectContainsAiCode(ctx context.Context, key string) (bool, error) {
	res, resp, err := f.Sonar.Projects.GetContainsAiCode(ctx, &sonar.ProjectsProjectOptions{Project: key})
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	return res.ContainsAiCode, nil
}

// FindQualityGate returns the quality gate with the given name, or (nil, nil)
// if no such gate exists. SonarQube exposes only a List endpoint, so this
// iterates the full list - fine for the handful of gates used in e2e tests.
func (f *Framework) FindQualityGate(ctx context.Context, name string) (*sonar.QualityGate, error) {
	res, resp, err := f.Sonar.Qualitygates.List(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Qualitygates {
		if res.Qualitygates[i].Name == name {
			return &res.Qualitygates[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// FindQualityProfile returns the quality profile matching name + language,
// or (nil, nil) if no such profile exists.
func (f *Framework) FindQualityProfile(ctx context.Context, name, language string) (*sonar.QualityProfile, error) {
	res, resp, err := f.Sonar.Qualityprofiles.Search(ctx, &sonar.QualityprofilesSearchOptions{Language: language})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Profiles {
		if res.Profiles[i].Name == name && res.Profiles[i].Language == language {
			return &res.Profiles[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// FindBuiltInQualityProfile returns a built-in quality profile of the given
// language that has active rules, or (nil, nil) if there is none. Built-in
// profile names change between SonarQube versions (e.g. "Sonar way" became
// "Sonar way core/extended/comprehensive"), so tests must not hardcode them.
func (f *Framework) FindBuiltInQualityProfile(ctx context.Context, language string) (*sonar.QualityProfile, error) {
	res, resp, err := f.Sonar.Qualityprofiles.Search(ctx, &sonar.QualityprofilesSearchOptions{Language: language})
	defer helpers.CloseBody(resp)

	if err != nil {
		return nil, err
	}

	for i := range res.Profiles {
		if res.Profiles[i].IsBuiltIn && res.Profiles[i].ActiveRuleCount > 0 {
			return &res.Profiles[i], nil
		}
	}

	return nil, nil //nolint:nilnil // intentional
}

// FetchRule returns the SonarQube rule with the given fully-qualified key
// (e.g. "java:my-custom-rule"), or (nil, nil) if no such rule exists.
func (f *Framework) FetchRule(ctx context.Context, key string) (*sonar.RulesDetails, error) {
	res, resp, err := f.Sonar.Rules.Show(ctx, &sonar.RulesShowOptions{Key: key})
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional
	}
	if err != nil {
		return nil, err
	}
	return &res.Rule, nil
}

// FetchSettingValue returns the SettingValue for the given key (scoped to
// component when non-empty), or (nil, nil) if SonarQube did not return a
// value for that key. Settings that were never set return (nil, nil) -
// callers treat that as the natural "not yet reconciled" state.
func (f *Framework) FetchSettingValue(ctx context.Context, component, key string) (*sonar.SettingValue, error) {
	opts := &sonar.SettingsValuesOptions{Keys: []string{key}}
	if component != "" {
		opts.Component = component
	}
	res, resp, err := f.Sonar.Settings.Values(ctx, opts)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Settings {
		if res.Settings[i].Key == key {
			return &res.Settings[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// FetchUser returns the SonarQube user with the given ID, or (nil, nil)
// if no such user exists. The provider stores the user ID in the
// external-name annotation, so the typical lookup is
// f.FetchUser(ctx, meta.GetExternalName(user)).
func (f *Framework) FetchUser(ctx context.Context, id string) (*sonar.UserV2, error) {
	u, resp, err := f.Sonar.V2.UsersManagement.Get(ctx, id)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// FindPermissionsTemplate returns the permissions template whose name
// exactly matches name, or (nil, nil) if no such template exists.
func (f *Framework) FindPermissionsTemplate(ctx context.Context, name string) (*sonar.PermissionTemplate, error) {
	res, resp, err := f.Sonar.Permissions.SearchTemplates(ctx, &sonar.PermissionsSearchTemplatesOptions{Query: name})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.PermissionTemplates {
		if res.PermissionTemplates[i].Name == name {
			return &res.PermissionTemplates[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// GroupPermissions returns the global permissions assigned to the named
// group. Returns an empty (non-nil) slice when SonarQube knows the group
// but it has no global permissions, and an error when the group is unknown
// or the API call fails.
func (f *Framework) GroupPermissions(ctx context.Context, groupName string) ([]string, error) {
	res, resp, err := f.Sonar.Permissions.Groups(ctx, &sonar.PermissionsGroupsOptions{Query: groupName})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Groups {
		if res.Groups[i].Name == groupName {
			perms := make([]string, len(res.Groups[i].Permissions))
			copy(perms, res.Groups[i].Permissions)
			return perms, nil
		}
	}
	return []string{}, nil
}

// UserPermissions returns the global permissions assigned to the named user.
// Returns an empty (non-nil) slice when SonarQube knows the user but it has
// no global permissions, and an error when the API call fails.
func (f *Framework) UserPermissions(ctx context.Context, login string) ([]string, error) {
	res, resp, err := f.Sonar.Permissions.Users(ctx, &sonar.PermissionsUsersOptions{Query: login})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Users {
		if res.Users[i].Login == login {
			perms := make([]string, len(res.Users[i].Permissions))
			copy(perms, res.Users[i].Permissions)
			return perms, nil
		}
	}
	return []string{}, nil
}

// QualityGateGroupSelected reports whether the named group is allowed to
// edit the named Quality Gate.
func (f *Framework) QualityGateGroupSelected(ctx context.Context, gateName, groupName string) (bool, error) {
	res, resp, err := f.Sonar.Qualitygates.SearchGroups(ctx, &sonar.QualitygatesSearchGroupsOptions{
		GateName: gateName,
		Query:    groupName,
		Selected: sonar.SelectionFilterAll,
	})
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	for i := range res.Groups {
		if res.Groups[i].Name == groupName {
			return res.Groups[i].Selected, nil
		}
	}
	return false, nil
}

// QualityGateUserSelected reports whether the user with the given login is
// allowed to edit the named Quality Gate.
func (f *Framework) QualityGateUserSelected(ctx context.Context, gateName, login string) (bool, error) {
	res, resp, err := f.Sonar.Qualitygates.SearchUsers(ctx, &sonar.QualitygatesSearchUsersOptions{
		GateName: gateName,
		Query:    login,
		Selected: sonar.SelectionFilterAll,
	})
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	for i := range res.Users {
		if res.Users[i].Login == login {
			return res.Users[i].Selected, nil
		}
	}
	return false, nil
}

// FindALMGitLabDefinitionByKey returns the GitLab ALM setting definition
// whose key exactly matches key, or (nil, nil) if no such definition exists.
func (f *Framework) FindALMGitLabDefinitionByKey(ctx context.Context, key string) (*sonar.GitlabDefinition, error) {
	res, resp, err := f.Sonar.AlmSettings.ListDefinitions(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Gitlab {
		if res.Gitlab[i].Key == key {
			return &res.Gitlab[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional: absence of definition is the natural "not yet created" sentinel
}

// FetchEmailConfiguration returns the email configuration with the given ID,
// or (nil, nil) if no such configuration exists. Use the resource's
// external-name annotation, which holds the SonarQube-assigned ID, as the
// lookup key.
func (f *Framework) FetchEmailConfiguration(ctx context.Context, id string) (*sonar.SystemEmailConfiguration, error) {
	res, resp, err := f.Sonar.V2.System.GetEmailConfiguration(ctx, id)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FindSlackIntegrationByID returns the Slack integration configuration with
// the given ID, or (nil, nil) if no such configuration exists. Use the
// resource's external-name annotation, which holds the SonarQube-assigned
// ID, as the lookup key. Slack integration is an Enterprise Edition feature.
func (f *Framework) FindSlackIntegrationByID(ctx context.Context, id string) (*sonar.IntegrationsIntegrationConfiguration, error) {
	res, resp, err := f.Sonar.V2.Integrations.ListIntegrationConfigurations(ctx, &sonar.IntegrationsListIntegrationConfigurationsOptions{
		IntegrationType: sonar.IntegrationTypeSlack,
	})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.IntegrationConfigurations {
		if res.IntegrationConfigurations[i].Id == id {
			return &res.IntegrationConfigurations[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional: no match is not an error condition for assertions
}

// FetchGitLabConfiguration returns the GitLab authentication configuration
// with the given ID, or (nil, nil) if no such configuration exists. Use the
// resource's external-name annotation, which holds the SonarQube-assigned
// ID, as the lookup key.
func (f *Framework) FetchGitLabConfiguration(ctx context.Context, id string) (*sonar.DopTranslationGitlabConfiguration, error) {
	res, resp, err := f.Sonar.V2.DopTranslation.GetGitlabConfiguration(ctx, id)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FindALMAzureDefinitionByKey returns the Azure ALM setting definition
// whose key exactly matches key, or (nil, nil) if no such definition exists.
func (f *Framework) FindALMAzureDefinitionByKey(ctx context.Context, key string) (*sonar.AzureDefinition, error) {
	res, resp, err := f.Sonar.AlmSettings.ListDefinitions(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Azure {
		if res.Azure[i].Key == key {
			return &res.Azure[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional: absence of definition is the natural "not yet created" sentinel
}

// FindALMBitbucketDefinitionByKey returns the Bitbucket Server ALM setting
// definition whose key exactly matches key, or (nil, nil) if no such
// definition exists.
func (f *Framework) FindALMBitbucketDefinitionByKey(ctx context.Context, key string) (*sonar.BitbucketDefinition, error) {
	res, resp, err := f.Sonar.AlmSettings.ListDefinitions(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Bitbucket {
		if res.Bitbucket[i].Key == key {
			return &res.Bitbucket[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional: absence of definition is the natural "not yet created" sentinel
}

// FindALMBitbucketCloudDefinitionByKey returns the Bitbucket Cloud ALM
// setting definition whose key exactly matches key, or (nil, nil) if no such
// definition exists.
func (f *Framework) FindALMBitbucketCloudDefinitionByKey(ctx context.Context, key string) (*sonar.BitbucketCloudDefinition, error) {
	res, resp, err := f.Sonar.AlmSettings.ListDefinitions(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.BitbucketCloud {
		if res.BitbucketCloud[i].Key == key {
			return &res.BitbucketCloud[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional: absence of definition is the natural "not yet created" sentinel
}

// FindGlobalWebhookByKey returns the global SonarQube webhook whose key
// exactly matches key, or (nil, nil) if no such webhook exists.
func (f *Framework) FindGlobalWebhookByKey(ctx context.Context, key string) (*sonar.WebhooksDefinition, error) {
	res, resp, err := f.Sonar.Webhooks.List(ctx, &sonar.WebhooksListOptions{})
	defer helpers.CloseBody(resp)

	if err != nil {
		return nil, err
	}

	for i := range res.Webhooks {
		if res.Webhooks[i].Key == key {
			return &res.Webhooks[i], nil
		}
	}

	return nil, nil //nolint:nilnil // intentional: absence is the natural "not found" sentinel
}

// FindInstalledPlugin returns the installed plugin with the given key,
// or (nil, nil) if no such plugin is installed.
func (f *Framework) FindInstalledPlugin(ctx context.Context, key string) (*sonar.PluginInstalled, error) {
	res, resp, err := f.Sonar.Plugins.Installed(ctx, nil)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}

	for i := range res.Plugins {
		if res.Plugins[i].Key == key {
			return &res.Plugins[i], nil
		}
	}

	return nil, nil //nolint:nilnil // intentional: absence is the natural "not installed" sentinel
}

// FindPendingInstallPlugin returns the pending-install entry for the given key,
// or (nil, nil) if no such plugin is queued. Plugins remain pending until
// SonarQube is restarted, so this is the expected state in e2e tests.
func (f *Framework) FindPendingInstallPlugin(ctx context.Context, key string) (*sonar.PluginPending, error) {
	res, resp, err := f.Sonar.Plugins.Pending(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}

	for i := range res.Installing {
		if res.Installing[i].Key == key {
			return &res.Installing[i], nil
		}
	}

	return nil, nil //nolint:nilnil // intentional: absence is the natural "not queued" sentinel
}

// FindALMGitHubDefinitionByKey returns the GitHub ALM setting definition
// whose key exactly matches key, or (nil, nil) if no such definition exists.
func (f *Framework) FindALMGitHubDefinitionByKey(ctx context.Context, key string) (*sonar.GithubDefinition, error) {
	res, resp, err := f.Sonar.AlmSettings.ListDefinitions(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.Github {
		if res.Github[i].Key == key {
			return &res.Github[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// FetchGitHubConfiguration returns the GitHub authentication configuration
// of the instance, or (nil, nil) if there is none. SonarQube supports a
// single one per instance.
func (f *Framework) FetchGitHubConfiguration(ctx context.Context) (*sonar.DopTranslationGithubConfiguration, error) {
	res, resp, err := f.Sonar.V2.DopTranslation.SearchGithubConfigurations(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	if res == nil || len(res.GithubConfigurations) == 0 {
		return nil, nil //nolint:nilnil // intentional: absence is the natural "not configured" sentinel
	}
	return &res.GithubConfigurations[0], nil
}

// FindPortfolioByKey returns the SonarQube portfolio with the given key,
// or (nil, nil) if no such portfolio exists. Portfolios are an Enterprise
// Edition feature; SonarQube returns 404 both when the key is unknown and
// when the running edition/license does not support portfolios at all.
func (f *Framework) FindPortfolioByKey(ctx context.Context, key string) (*sonar.ViewDetails, error) {
	res, resp, err := f.Sonar.Views.Show(ctx, &sonar.ViewsShowOptions{Key: key})
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FindRemediationAgentSchedule returns the scheduled remediation agent
// configuration with the given identifier (a project key, or "*" for the
// instance-wide one), or (nil, nil) if there is none. This is an Enterprise
// Edition feature.
func (f *Framework) FindRemediationAgentSchedule(ctx context.Context, scheduleID string) (*sonar.RemediationAgentScheduledAgentConfigResource, error) {
	res, resp, err := f.Sonar.V2.RemediationAgent.GetScheduledAgentConfig(ctx, scheduleID)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FindApplicationByKey returns the SonarQube application with the given
// key, or (nil, nil) if no such application exists. Applications are an
// Enterprise Edition feature; SonarQube returns 404 both when the key is
// unknown and when the running edition does not support applications.
func (f *Framework) FindApplicationByKey(ctx context.Context, key string) (*sonar.ApplicationDetails, error) {
	res, resp, err := f.Sonar.Applications.Show(ctx, &sonar.ApplicationsShowOptions{Application: key})
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil //nolint:nilnil // intentional
	}
	return &res.Application, nil
}

// FindDevOpsPermissionMapping returns the permission mapping of the given
// GitHub or GitLab role, or (nil, nil) if the platform has no such mapping.
// Permission mappings require a commercial edition of SonarQube.
func (f *Framework) FindDevOpsPermissionMapping(ctx context.Context, platform, role string) (*sonar.DopTranslationPermissionMapping, error) {
	search := f.Sonar.V2.DopTranslation.SearchGithubPermissionMappings
	if platform == "gitlab" {
		search = f.Sonar.V2.DopTranslation.SearchGitlabPermissionMappings
	}
	res, resp, err := search(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	for i := range res.PermissionMappings {
		if res.PermissionMappings[i].Role == role {
			return &res.PermissionMappings[i], nil
		}
	}
	return nil, nil //nolint:nilnil // intentional
}

// FetchSCALicenseProfile returns the SCA license profile with the given
// identifier, along with its category and license policies, or (nil, nil)
// if no such license profile exists. SCA license profiles are an Enterprise
// Edition feature that needs SCA to be enabled.
func (f *Framework) FetchSCALicenseProfile(ctx context.Context, id string) (*sonar.ScaLicenseProfileDetails, error) {
	res, resp, err := f.Sonar.V2.Sca.GetLicenseProfile(ctx, &sonar.ScaLicenseProfileGetOptions{Key: id})
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FetchDashboard returns the SonarQube custom dashboard with the given ID, or
// (nil, nil) if no such dashboard exists. Custom dashboards are an Enterprise
// Edition feature.
func (f *Framework) FetchDashboard(ctx context.Context, id string) (*sonar.DashboardsDashboardResponse, error) {
	res, resp, err := f.Sonar.V2.Dashboards.Get(ctx, id)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// SCALicenseProfileProjects returns the sorted keys of the projects assigned
// to the SCA license profile with the given identifier.
func (f *Framework) SCALicenseProfileProjects(ctx context.Context, id string) ([]string, error) {
	return instance.FetchSCALicenseProfileProjects(ctx, f.Sonar.V2.Sca, id)
}

// FetchLicense returns the license currently applied to the SonarQube
// instance. SonarQube always returns 200 from this endpoint - even an
// unlicensed Enterprise/Data Center instance reports a License with empty
// fields - so callers should inspect the returned fields rather than
// treating an error as "no license".
func (f *Framework) FetchLicense(ctx context.Context) (*sonar.License, error) {
	res, resp, err := f.Sonar.Editions.Get(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	return &res.License, nil
}

// FetchInstanceNewCodePeriod returns the instance-wide default new code period
// as reported by SonarQube.
func (f *Framework) FetchInstanceNewCodePeriod(ctx context.Context) (*sonar.NewCodePeriodsShow, error) {
	res, resp, err := f.Sonar.NewCodePeriods.Show(ctx, &sonar.NewCodePeriodsShowOptions{})
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FetchCleanCodePolicyMode returns the Clean Code policy mode of the
// SonarQube instance (MQR or STANDARD_EXPERIENCE).
func (f *Framework) FetchCleanCodePolicyMode(ctx context.Context) (string, error) {
	res, resp, err := f.Sonar.V2.CleanCodePolicy.GetMode(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return "", err
	}
	if res == nil {
		return "", errEmptyResponse
	}
	return res.Mode, nil
}

// FetchComputeEngineWorkerCount returns the number of Compute Engine workers
// of the SonarQube instance.
func (f *Framework) FetchComputeEngineWorkerCount(ctx context.Context) (*sonar.CeWorkerCount, error) {
	res, resp, err := f.Sonar.Ce.WorkerCount(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, errEmptyResponse
	}
	return res, nil
}

// SetComputeEngineWorkerCount sets the number of Compute Engine workers of
// the SonarQube instance directly, bypassing the provider. Enterprise only.
func (f *Framework) SetComputeEngineWorkerCount(ctx context.Context, count int64) error {
	resp, err := f.Sonar.Ce.SetWorkerCount(ctx, &sonar.CeSetWorkerCountOptions{Count: count})
	defer helpers.CloseBody(resp)
	return err
}

// FetchSCIMEnabled reports whether SCIM provisioning is enabled on the
// SonarQube instance. Enterprise only.
func (f *Framework) FetchSCIMEnabled(ctx context.Context) (bool, error) {
	res, resp, err := f.Sonar.ScimManagement.Status(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, errEmptyResponse
	}
	return res.Enabled, nil
}

// FetchSCAEnabled reports whether Software Composition Analysis is enabled
// on the SonarQube instance. Enterprise only.
func (f *Framework) FetchSCAEnabled(ctx context.Context) (bool, error) {
	res, resp, err := f.Sonar.V2.Sca.GetEnablement(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	if res == nil {
		return false, errEmptyResponse
	}
	return res.Enablement, nil
}

// SetDefaultProjectVisibility sets the default visibility of new projects
// directly, bypassing the provider.
func (f *Framework) SetDefaultProjectVisibility(ctx context.Context, visibility string) error {
	resp, err := f.Sonar.Projects.UpdateDefaultVisibility(ctx, &sonar.ProjectsUpdateDefaultVisibilityOptions{ProjectVisibility: visibility})
	defer helpers.CloseBody(resp)
	return err
}

// QualityProfileGroupSelected reports whether the named group is allowed to
// edit the Quality Profile identified by name and language.
func (f *Framework) QualityProfileGroupSelected(ctx context.Context, language, qualityProfile, groupName string) (bool, error) {
	res, resp, err := f.Sonar.Qualityprofiles.SearchGroups(ctx, &sonar.QualityprofilesSearchGroupsOptions{
		Language:       language,
		QualityProfile: qualityProfile,
		Query:          groupName,
		Selected:       sonar.SelectionFilterAll,
	})
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	for i := range res.Groups {
		if res.Groups[i].Name == groupName {
			return res.Groups[i].Selected, nil
		}
	}
	return false, nil
}

// QualityProfileUserSelected reports whether the user with the given login
// is allowed to edit the Quality Profile identified by name and language.
func (f *Framework) QualityProfileUserSelected(ctx context.Context, language, qualityProfile, login string) (bool, error) {
	res, resp, err := f.Sonar.Qualityprofiles.SearchUsers(ctx, &sonar.QualityprofilesSearchUsersOptions{
		Language:       language,
		QualityProfile: qualityProfile,
		Query:          login,
		Selected:       sonar.SelectionFilterAll,
	})
	defer helpers.CloseBody(resp)
	if err != nil {
		return false, err
	}
	for i := range res.Users {
		if res.Users[i].Login == login {
			return res.Users[i].Selected, nil
		}
	}
	return false, nil
}

// FindLLMProviderByID returns the SonarQube LLM provider with the given ID,
// or (nil, nil) if no such provider exists. LLM providers are an Enterprise
// Edition feature.
func (f *Framework) FindLLMProviderByID(ctx context.Context, id string) (*sonar.LlmConnectivityLlmProviderResponse, error) {
	res, resp, err := f.Sonar.V2.LlmConnectivity.GetProvider(ctx, id)
	defer helpers.CloseBody(resp)
	if common.IsResponseNotFound(resp) {
		return nil, nil //nolint:nilnil // intentional: 404 is the natural absence sentinel
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

// FetchAICodeFixEnablement returns the instance-wide AI CodeFix enablement.
// AI CodeFix is an Enterprise Edition feature.
func (f *Framework) FetchAICodeFixEnablement(ctx context.Context) (*sonar.FixSuggestionsFeatureEnablement, error) {
	res, resp, err := f.Sonar.V2.FixSuggestions.GetEnablement(ctx)
	defer helpers.CloseBody(resp)
	if err != nil {
		return nil, err
	}
	return res, nil
}
