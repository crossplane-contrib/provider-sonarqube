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

package instance

import (
	"context"
	"net/http"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache/cachetest"
)

// countingRulesClient is a RulesClient counting its calls. Other methods
// panic through the nil embedded interface.
type countingRulesClient struct {
	RulesClient

	// searches counts the calls of Search.
	searches int
	// writes counts the calls of Update and Delete.
	writes int
}

// Search returns one rule.
func (c *countingRulesClient) Search(context.Context, *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
	c.searches++

	return &sonar.RulesSearch{Rules: []sonar.RulesDetails{{Key: "java:S1000"}}, Paging: sonar.Paging{Total: 1}}, okResponse(), nil
}

// Update counts the call.
func (c *countingRulesClient) Update(context.Context, *sonar.RulesUpdateOptions) (*sonar.RulesUpdate, *http.Response, error) {
	c.writes++

	return &sonar.RulesUpdate{}, okResponse(), nil
}

// Delete counts the call.
func (c *countingRulesClient) Delete(context.Context, *sonar.RulesDeleteOptions) (*http.Response, error) {
	c.writes++

	return okResponse(), nil
}

// shownProfile returns a profile whose rules were last updated at noon.
func shownProfile() sonar.QualityprofilesShownProfile {
	return sonar.QualityprofilesShownProfile{Key: "profile", RulesUpdatedAt: "2026-01-01T12:00:00+0000", ActiveRuleCount: 1}
}

// responseAt returns a response sent at the given date.
func responseAt(date string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Date": {date}}, Body: http.NoBody}
}

// TestFetchQualityProfileRules tests when two consecutive observations of a
// Quality Profile share its rules.
func TestFetchQualityProfileRules(t *testing.T) {
	t.Parallel()

	settled := responseAt("Thu, 01 Jan 2026 12:01:00 GMT") //nolint:bodyclose // no body

	cases := map[string]struct {
		disabled     bool
		resp         *http.Response
		change       func(profile *sonar.QualityprofilesShownProfile)
		wantSearches int
	}{
		"Unchanged":              {resp: settled, wantSearches: 1},
		"Disabled":               {disabled: true, resp: settled, wantSearches: 2},
		"RulesUpdated":           {resp: settled, change: func(p *sonar.QualityprofilesShownProfile) { p.RulesUpdatedAt = "2026-01-01T12:00:01+0000" }, wantSearches: 2},
		"RuleCountChanged":       {resp: settled, change: func(p *sonar.QualityprofilesShownProfile) { p.ActiveRuleCount++ }, wantSearches: 2},
		"DeprecatedCountChanged": {resp: settled, change: func(p *sonar.QualityprofilesShownProfile) { p.ActiveDeprecatedRuleCount++ }, wantSearches: 2},
		"OtherProfile":           {resp: settled, change: func(p *sonar.QualityprofilesShownProfile) { p.Key = "other" }, wantSearches: 2},
		"RecentlyUpdated":        {resp: responseAt("Thu, 01 Jan 2026 12:00:59 GMT"), wantSearches: 2}, //nolint:bodyclose // no body
		"NoDate":                 {resp: okResponse(), wantSearches: 2},                                //nolint:bodyclose // no body
		"NoResponse":             {wantSearches: 2},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			scoped := cachetest.NewScoped(t)
			if tc.disabled {
				scoped = cachetest.Disabled()
			}

			client := &countingRulesClient{}
			profile := shownProfile()

			for range 2 {
				rules, err := FetchQualityProfileRules(context.Background(), client, scoped, &profile, tc.resp)
				if err != nil || len(rules.Rules) != 1 {
					t.Fatalf("FetchQualityProfileRules() = %v, %v, want 1 rule", rules, err)
				}

				if tc.change != nil {
					tc.change(&profile)
				}
			}

			if client.searches != tc.wantSearches {
				t.Errorf("Search() called %d times, want %d", client.searches, tc.wantSearches)
			}
		})
	}
}

// TestFetchQualityProfileRulesUnknownUpdate tests that rules are not cached
// without a valid update date.
func TestFetchQualityProfileRulesUnknownUpdate(t *testing.T) {
	t.Parallel()

	client := &countingRulesClient{}
	profile := shownProfile()
	profile.RulesUpdatedAt = ""
	scoped := cachetest.NewScoped(t)

	for range 2 {
		_, err := FetchQualityProfileRules(context.Background(), client, scoped, &profile, responseAt("Thu, 01 Jan 2026 12:01:00 GMT")) //nolint:bodyclose // no body
		if err != nil {
			t.Fatalf("FetchQualityProfileRules() error = %v", err)
		}
	}

	if client.searches != 2 {
		t.Errorf("Search() called %d times, want 2", client.searches)
	}
}

// TestFetchQualityProfileRulesIncomplete tests that rules are returned but not
// cached when their number differs from the active rule count of the profile.
func TestFetchQualityProfileRulesIncomplete(t *testing.T) {
	t.Parallel()

	client := &countingRulesClient{}
	profile := shownProfile()
	profile.ActiveRuleCount = 2
	scoped := cachetest.NewScoped(t)

	for range 2 {
		rules, err := FetchQualityProfileRules(context.Background(), client, scoped, &profile, responseAt("Thu, 01 Jan 2026 12:01:00 GMT")) //nolint:bodyclose // no body
		if err != nil || len(rules.Rules) != 1 {
			t.Fatalf("FetchQualityProfileRules() = %v, %v, want 1 rule", rules, err)
		}
	}

	if client.searches != 2 {
		t.Errorf("Search() called %d times, want 2", client.searches)
	}
}

// TestNewCachedRulesClient tests that the raw client is used when the cache
// is disabled, and that rule writes invalidate the cached rules.
func TestNewCachedRulesClient(t *testing.T) {
	t.Parallel()

	inner := &countingRulesClient{}
	if got := NewCachedRulesClient(inner, cachetest.Disabled()); got != inner {
		t.Errorf("NewCachedRulesClient() with a noop store = %T, want the raw client", got)
	}

	writes := map[string]func(client RulesClient) error{
		"Update": func(client RulesClient) error {
			_, _, err := client.Update(context.Background(), &sonar.RulesUpdateOptions{}) //nolint:bodyclose // no body

			return err
		},
		"Delete": func(client RulesClient) error {
			_, err := client.Delete(context.Background(), &sonar.RulesDeleteOptions{}) //nolint:bodyclose // no body

			return err
		},
	}

	for name, write := range writes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			scoped := cache.NewScoped(cachetest.NewStore(t), t.Name())
			client := &countingRulesClient{}
			cached := NewCachedRulesClient(client, scoped)
			profile := shownProfile()

			for range 2 {
				_, err := FetchQualityProfileRules(context.Background(), cached, scoped, &profile, responseAt("Thu, 01 Jan 2026 12:01:00 GMT")) //nolint:bodyclose // no body
				if err != nil {
					t.Fatalf("FetchQualityProfileRules() error = %v", err)
				}

				err = write(cached)
				if err != nil {
					t.Fatalf("%s() error = %v", name, err)
				}
			}

			if client.searches != 2 || client.writes != 2 {
				t.Errorf("client received %d searches and %d writes, want 2 and 2", client.searches, client.writes)
			}
		})
	}
}
