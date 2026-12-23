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

package usergroupassociation

import (
	"context"
	"net/http"

	"github.com/pkg/errors"

	"github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
)

// qualityGate describes QualityGateUsergroupAssociation resources.
func qualityGate() kind[*v1alpha1.QualityGateUsergroupAssociation, iam.QualityGateUsergroupAssociationClient] {
	desired := func(association *v1alpha1.QualityGateUsergroupAssociation) grant {
		return newGrant(association.Spec.ForProvider.GroupName, association.Spec.ForProvider.Login, "", association.Spec.ForProvider.GateName)
	}

	return kind[*v1alpha1.QualityGateUsergroupAssociation, iam.QualityGateUsergroupAssociationClient]{
		gvk:       v1alpha1.QualityGateUsergroupAssociationGroupVersionKind,
		object:    &v1alpha1.QualityGateUsergroupAssociation{},
		list:      &v1alpha1.QualityGateUsergroupAssociationList{},
		newClient: iam.NewQualityGateUsergroupAssociationClient,
		desired:   desired,
		externalName: func(association *v1alpha1.QualityGateUsergroupAssociation) string {
			return iam.BuildQualityGateUsergroupAssociationExternalName(&association.Spec.ForProvider)
		},
		// Group and gate names may contain ":", which makes the external name
		// ambiguous, so the spec is used when it builds the same name.
		parse: func(association *v1alpha1.QualityGateUsergroupAssociation, externalName string) (grant, error) {
			if externalName == iam.BuildQualityGateUsergroupAssociationExternalName(&association.Spec.ForProvider) {
				return desired(association), nil
			}

			subjectType, subject, name, err := iam.ParseQualityGateUsergroupAssociationExternalName(externalName)

			return grant{subjectType: subjectType, subject: subject, name: name}, err
		},
		observe: observeQualityGate,
		upToDate: func(association *v1alpha1.QualityGateUsergroupAssociation) bool {
			return iam.IsQualityGateUsergroupAssociationUpToDate(&association.Spec.ForProvider, &association.Status.AtProvider)
		},
		add: func(ctx context.Context, sonarClient iam.QualityGateUsergroupAssociationClient, g grant) (*http.Response, error) {
			if g.isGroup() {
				return sonarClient.AddGroup(ctx, iam.GenerateQualityGateAddGroupOptions(g.name, g.subject))
			}

			return sonarClient.AddUser(ctx, iam.GenerateQualityGateAddUserOptions(g.name, g.subject))
		},
		remove: func(ctx context.Context, sonarClient iam.QualityGateUsergroupAssociationClient, g grant) (*http.Response, error) {
			if g.isGroup() {
				return sonarClient.RemoveGroup(ctx, iam.GenerateQualityGateRemoveGroupOptions(g.name, g.subject))
			}

			return sonarClient.RemoveUser(ctx, iam.GenerateQualityGateRemoveUserOptions(g.name, g.subject))
		},
	}
}

// observeQualityGate looks up a grant among the subjects selected on a
// Quality Gate, and copies it to the status of the resource.
func observeQualityGate(ctx context.Context, sonarClient iam.QualityGateUsergroupAssociationClient, scoped cache.Scoped, association *v1alpha1.QualityGateUsergroupAssociation, observed grant) (bool, error) {
	if observed.isGroup() {
		groups, exists, err := iam.QualityGateSelectedGroups(ctx, sonarClient, scoped, observed.name)
		group := groups[observed.subject]

		if err != nil || !exists || !group.Selected {
			return false, errors.Wrap(err, "cannot search quality gate groups")
		}

		association.Status.AtProvider = iam.GenerateQualityGateGroupAssociationObservation(observed.name, &group)

		return true, nil
	}

	users, exists, err := iam.QualityGateSelectedUsers(ctx, sonarClient, scoped, observed.name)
	user := users[observed.subject]

	if err != nil || !exists || !user.Selected {
		return false, errors.Wrap(err, "cannot search quality gate users")
	}

	association.Status.AtProvider = iam.GenerateQualityGateUserAssociationObservation(observed.name, &user)

	return true, nil
}

// qualityProfile describes QualityProfileUsergroupAssociation resources.
func qualityProfile() kind[*v1alpha1.QualityProfileUsergroupAssociation, iam.QualityProfileUsergroupAssociationClient] {
	return kind[*v1alpha1.QualityProfileUsergroupAssociation, iam.QualityProfileUsergroupAssociationClient]{
		gvk:       v1alpha1.QualityProfileUsergroupAssociationGroupVersionKind,
		object:    &v1alpha1.QualityProfileUsergroupAssociation{},
		list:      &v1alpha1.QualityProfileUsergroupAssociationList{},
		newClient: iam.NewQualityProfileUsergroupAssociationClient,
		desired: func(association *v1alpha1.QualityProfileUsergroupAssociation) grant {
			return newGrant(association.Spec.ForProvider.GroupName, association.Spec.ForProvider.Login, association.Spec.ForProvider.Language, association.Spec.ForProvider.QualityProfile)
		},
		externalName: func(association *v1alpha1.QualityProfileUsergroupAssociation) string {
			return iam.BuildQualityProfileUsergroupAssociationExternalName(&association.Spec.ForProvider)
		},
		parse: func(_ *v1alpha1.QualityProfileUsergroupAssociation, externalName string) (grant, error) {
			subjectType, subject, language, name, err := iam.ParseQualityProfileUsergroupAssociationExternalName(externalName)

			return grant{subjectType: subjectType, subject: subject, language: language, name: name}, err
		},
		observe: observeQualityProfile,
		upToDate: func(association *v1alpha1.QualityProfileUsergroupAssociation) bool {
			return iam.IsQualityProfileUsergroupAssociationUpToDate(&association.Spec.ForProvider, &association.Status.AtProvider)
		},
		add: func(ctx context.Context, sonarClient iam.QualityProfileUsergroupAssociationClient, g grant) (*http.Response, error) {
			if g.isGroup() {
				return sonarClient.AddGroup(ctx, iam.GenerateQualityProfileAddGroupOptions(g.language, g.name, g.subject))
			}

			return sonarClient.AddUser(ctx, iam.GenerateQualityProfileAddUserOptions(g.language, g.name, g.subject))
		},
		remove: func(ctx context.Context, sonarClient iam.QualityProfileUsergroupAssociationClient, g grant) (*http.Response, error) {
			if g.isGroup() {
				return sonarClient.RemoveGroup(ctx, iam.GenerateQualityProfileRemoveGroupOptions(g.language, g.name, g.subject))
			}

			return sonarClient.RemoveUser(ctx, iam.GenerateQualityProfileRemoveUserOptions(g.language, g.name, g.subject))
		},
	}
}

// observeQualityProfile looks up a grant among the subjects selected on a
// Quality Profile, and copies it to the status of the resource.
func observeQualityProfile(ctx context.Context, sonarClient iam.QualityProfileUsergroupAssociationClient, scoped cache.Scoped, association *v1alpha1.QualityProfileUsergroupAssociation, observed grant) (bool, error) {
	if observed.isGroup() {
		groups, exists, err := iam.QualityProfileSelectedGroups(ctx, sonarClient, scoped, observed.language, observed.name)
		group := groups[observed.subject]

		if err != nil || !exists || !group.Selected {
			return false, errors.Wrap(err, "cannot search quality profile groups")
		}

		association.Status.AtProvider = iam.GenerateQualityProfileGroupAssociationObservation(observed.language, observed.name, &group)

		return true, nil
	}

	users, exists, err := iam.QualityProfileSelectedUsers(ctx, sonarClient, scoped, observed.language, observed.name)
	user := users[observed.subject]

	if err != nil || !exists || !user.Selected {
		return false, errors.Wrap(err, "cannot search quality profile users")
	}

	association.Status.AtProvider = iam.GenerateQualityProfileUserAssociationObservation(observed.language, observed.name, &user)

	return true, nil
}
