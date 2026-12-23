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
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/iam"
)

// TestKinds runs every test against every association kind.
func TestKinds(t *testing.T) {
	t.Parallel()

	qualityGateFixture().run(t)
	qualityProfileFixture().run(t)
}

// fakeQualityGates is an association client of the fake SonarQube.
type fakeQualityGates struct {
	*server
}

// AddGroup records the request.
func (f fakeQualityGates) AddGroup(_ context.Context, options *sonar.QualitygatesAddGroupOptions) (*http.Response, error) {
	return f.write(*options)
}

// AddUser records the request.
func (f fakeQualityGates) AddUser(_ context.Context, options *sonar.QualitygatesAddUserOptions) (*http.Response, error) {
	return f.write(*options)
}

// RemoveGroup records the request.
func (f fakeQualityGates) RemoveGroup(_ context.Context, options *sonar.QualitygatesRemoveGroupOptions) (*http.Response, error) {
	return f.write(*options)
}

// RemoveUser records the request.
func (f fakeQualityGates) RemoveUser(_ context.Context, options *sonar.QualitygatesRemoveUserOptions) (*http.Response, error) {
	return f.write(*options)
}

// SearchGroups returns the requested page of principals.
func (f fakeQualityGates) SearchGroups(_ context.Context, options *sonar.QualitygatesSearchGroupsOptions) (*sonar.QualitygatesSearchGroups, *http.Response, error) {
	principals, paging, resp, err := f.search(options.Page, options.GateName == testName && options.Query == "" && options.Selected == sonar.SelectionFilterSelected)
	if err != nil {
		return nil, resp, err
	}

	result := &sonar.QualitygatesSearchGroups{Paging: paging}
	for _, found := range principals {
		result.Groups = append(result.Groups, sonar.QualityGateGroup{Name: found.name, Selected: found.selected})
	}

	return result, resp, nil
}

// SearchUsers returns the requested page of principals.
func (f fakeQualityGates) SearchUsers(_ context.Context, options *sonar.QualitygatesSearchUsersOptions) (*sonar.QualitygatesSearchUsers, *http.Response, error) {
	principals, paging, resp, err := f.search(options.Page, options.GateName == testName && options.Query == "" && options.Selected == sonar.SelectionFilterSelected)
	if err != nil {
		return nil, resp, err
	}

	result := &sonar.QualitygatesSearchUsers{Paging: paging}
	for _, found := range principals {
		result.Users = append(result.Users, sonar.QualityGateUser{Login: found.name, Selected: found.selected})
	}

	return result, resp, nil
}

// fakeQualityProfiles is an association client of the fake SonarQube.
type fakeQualityProfiles struct {
	*server
}

// AddGroup records the request.
func (f fakeQualityProfiles) AddGroup(_ context.Context, options *sonar.QualityprofilesAddGroupOptions) (*http.Response, error) {
	return f.write(*options)
}

// AddUser records the request.
func (f fakeQualityProfiles) AddUser(_ context.Context, options *sonar.QualityprofilesAddUserOptions) (*http.Response, error) {
	return f.write(*options)
}

// RemoveGroup records the request.
func (f fakeQualityProfiles) RemoveGroup(_ context.Context, options *sonar.QualityprofilesRemoveGroupOptions) (*http.Response, error) {
	return f.write(*options)
}

// RemoveUser records the request.
func (f fakeQualityProfiles) RemoveUser(_ context.Context, options *sonar.QualityprofilesRemoveUserOptions) (*http.Response, error) {
	return f.write(*options)
}

// SearchGroups returns the requested page of principals.
func (f fakeQualityProfiles) SearchGroups(_ context.Context, options *sonar.QualityprofilesSearchGroupsOptions) (*sonar.QualityprofilesSearchGroups, *http.Response, error) {
	principals, paging, resp, err := f.search(options.Page, options.QualityProfile == testName && options.Language == testLanguage && options.Query == "" && options.Selected == sonar.SelectionFilterSelected)
	if err != nil {
		return nil, resp, err
	}

	result := &sonar.QualityprofilesSearchGroups{Paging: paging}
	for _, found := range principals {
		result.Groups = append(result.Groups, sonar.QualityprofilesProfileGroup{Name: found.name, Selected: found.selected})
	}

	return result, resp, nil
}

// SearchUsers returns the requested page of principals.
func (f fakeQualityProfiles) SearchUsers(_ context.Context, options *sonar.QualityprofilesSearchUsersOptions) (*sonar.QualityprofilesSearchUsers, *http.Response, error) {
	principals, paging, resp, err := f.search(options.Page, options.QualityProfile == testName && options.Language == testLanguage && options.Query == "" && options.Selected == sonar.SelectionFilterSelected)
	if err != nil {
		return nil, resp, err
	}

	result := &sonar.QualityprofilesSearchUsers{Paging: paging}
	for _, found := range principals {
		result.Users = append(result.Users, sonar.QualityprofilesProfileUser{Login: found.name, Selected: found.selected})
	}

	return result, resp, nil
}

// qualityGateFixture returns the fixture of the kind.
func qualityGateFixture() fixture[*v1alpha1.QualityGateUsergroupAssociation, iam.QualityGateUsergroupAssociationClient] {
	return fixture[*v1alpha1.QualityGateUsergroupAssociation, iam.QualityGateUsergroupAssociationClient]{
		kind:      qualityGate(),
		newClient: func(s *server) iam.QualityGateUsergroupAssociationClient { return fakeQualityGates{server: s} },
		newResource: func(groupName, login *string) *v1alpha1.QualityGateUsergroupAssociation {
			return &v1alpha1.QualityGateUsergroupAssociation{Spec: v1alpha1.QualityGateUsergroupAssociationSpec{
				ForProvider: v1alpha1.QualityGateUsergroupAssociationParameters{GateName: testName, GroupName: groupName, Login: login},
			}}
		},
		status:             func(association *v1alpha1.QualityGateUsergroupAssociation) any { return association.Status.AtProvider },
		externalNameSuffix: ":" + testName,
		wantStatus: func(groupName, login string) any {
			if groupName == "" && login == "" {
				return v1alpha1.QualityGateUsergroupAssociationObservation{}
			}

			return v1alpha1.QualityGateUsergroupAssociationObservation{GateName: testName, GroupName: groupName, Login: login}
		},
		wantAdd: func(subjectType, subject string) any {
			if subjectType == iam.SubjectTypeGroup {
				return sonar.QualitygatesAddGroupOptions{GateName: testName, GroupName: subject}
			}

			return sonar.QualitygatesAddUserOptions{GateName: testName, Login: subject}
		},
		wantRemove: func(subjectType, subject string) any {
			if subjectType == iam.SubjectTypeGroup {
				return sonar.QualitygatesRemoveGroupOptions{GateName: testName, GroupName: subject}
			}

			return sonar.QualitygatesRemoveUserOptions{GateName: testName, Login: subject}
		},
	}
}

// qualityProfileFixture returns the fixture of the kind.
func qualityProfileFixture() fixture[*v1alpha1.QualityProfileUsergroupAssociation, iam.QualityProfileUsergroupAssociationClient] {
	return fixture[*v1alpha1.QualityProfileUsergroupAssociation, iam.QualityProfileUsergroupAssociationClient]{
		kind:      qualityProfile(),
		newClient: func(s *server) iam.QualityProfileUsergroupAssociationClient { return fakeQualityProfiles{server: s} },
		newResource: func(groupName, login *string) *v1alpha1.QualityProfileUsergroupAssociation {
			return &v1alpha1.QualityProfileUsergroupAssociation{Spec: v1alpha1.QualityProfileUsergroupAssociationSpec{
				ForProvider: v1alpha1.QualityProfileUsergroupAssociationParameters{QualityProfile: testName, Language: testLanguage, GroupName: groupName, Login: login},
			}}
		},
		status: func(association *v1alpha1.QualityProfileUsergroupAssociation) any {
			return association.Status.AtProvider
		},
		externalNameSuffix: ":" + testLanguage + ":" + testName,
		wantStatus: func(groupName, login string) any {
			if groupName == "" && login == "" {
				return v1alpha1.QualityProfileUsergroupAssociationObservation{}
			}

			return v1alpha1.QualityProfileUsergroupAssociationObservation{QualityProfile: testName, Language: testLanguage, GroupName: groupName, Login: login}
		},
		wantAdd: func(subjectType, subject string) any {
			if subjectType == iam.SubjectTypeGroup {
				return sonar.QualityprofilesAddGroupOptions{QualityProfile: testName, Language: testLanguage, Group: subject}
			}

			return sonar.QualityprofilesAddUserOptions{QualityProfile: testName, Language: testLanguage, Login: subject}
		},
		wantRemove: func(subjectType, subject string) any {
			if subjectType == iam.SubjectTypeGroup {
				return sonar.QualityprofilesRemoveGroupOptions{QualityProfile: testName, Language: testLanguage, Group: subject}
			}

			return sonar.QualityprofilesRemoveUserOptions{QualityProfile: testName, Language: testLanguage, Login: subject}
		},
	}
}
