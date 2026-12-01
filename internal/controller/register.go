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

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/provider-sonarqube/internal/controller/config"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/devopspermissionmapping"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/group"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/permissions"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/permissionstemplate"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/qualitygateusergroupassociation"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/qualityprofileusergroupassociation"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/user"
	"github.com/crossplane/provider-sonarqube/internal/controller/iam/usertoken"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/application"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/dashboard"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/emailconfiguration"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/instanceconfiguration"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/license"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/newcodeperiod"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/plugin"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/portfolio"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/project"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/qualitygate"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/qualityprofile"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/remediationagentschedule"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/rule"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/scalicenseprofile"
	"github.com/crossplane/provider-sonarqube/internal/controller/instance/settings"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/aicodefixconfiguration"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/alm/almazure"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/alm/almbitbucket"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/alm/almbitbucketcloud"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/alm/almgithub"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/alm/almgitlab"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/githubconfiguration"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/gitlabconfiguration"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/jiraorganizationbinding"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/jiraprojectbinding"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/llmprovider"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/slackintegration"
	"github.com/crossplane/provider-sonarqube/internal/controller/integration/webhook"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

// SetupGated creates all SonarQube controllers with safe-start support and
// adds them to the supplied manager.
func SetupGated(mgr ctrl.Manager, opts helpers.Options) error {
	for _, setup := range []func(ctrl.Manager, helpers.Options) error{
		config.Setup,
		application.SetupGated,
		dashboard.SetupGated,
		emailconfiguration.SetupGated,
		instanceconfiguration.SetupGated,
		license.SetupGated,
		newcodeperiod.SetupGated,
		qualitygate.SetupGated,
		qualitygateusergroupassociation.SetupGated,
		qualityprofile.SetupGated,
		qualityprofileusergroupassociation.SetupGated,
		settings.SetupGated,
		plugin.SetupGated,
		portfolio.SetupGated,
		project.SetupGated,
		remediationagentschedule.SetupGated,
		rule.SetupGated,
		scalicenseprofile.SetupGated,
		user.SetupGated,
		usertoken.SetupGated,
		group.SetupGated,
		permissions.SetupGated,
		permissionstemplate.SetupGated,
		devopspermissionmapping.SetupGated,
		almazure.SetupGated,
		almbitbucket.SetupGated,
		almbitbucketcloud.SetupGated,
		almgitlab.SetupGated,
		almgithub.SetupGated,
		githubconfiguration.SetupGated,
		gitlabconfiguration.SetupGated,
		slackintegration.SetupGated,
		webhook.SetupGated,
		llmprovider.SetupGated,
		aicodefixconfiguration.SetupGated,
		jiraorganizationbinding.SetupGated,
		jiraprojectbinding.SetupGated,
	} {
		err := setup(mgr, opts)
		if err != nil {
			return err
		}
	}

	return nil
}
