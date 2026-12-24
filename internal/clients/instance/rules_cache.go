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
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// qualityProfileRulesCacheNamespace is the cache namespace of the rules
	// active in a Quality Profile.
	qualityProfileRulesCacheNamespace = "rules/search"

	// qualityProfileRulesLifetime is how long the rules of an unchanged
	// Quality Profile are cached. It bounds the staleness of the rule
	// attributes whose changes do not update the profile.
	qualityProfileRulesLifetime = 10 * time.Minute

	// qualityProfileRulesSettleTime is the age from which the last rule
	// update of a Quality Profile identifies its rules. It covers the
	// one-second precision of the timestamp and the indexing of the rules.
	qualityProfileRulesSettleTime = time.Minute
)

// errIncompleteRules reports that the number of fetched rules differs from the
// number of active rules of the Quality Profile.
var errIncompleteRules = errors.New("fetched rules do not match the active rule count of the quality profile")

// FetchQualityProfileRules returns the rules active in the given Quality
// Profile. They are cached in scoped until the profile reports another update
// of its rules or another number of active rules.
//
// profile and resp must come from the same request, sent just before the
// call. The rules are not cached when resp has no Date header, or when their
// number differs from the active rule count of profile. The result is shared
// and must be treated as read-only.
func FetchQualityProfileRules(ctx context.Context, rulesClient RulesClient, scoped cache.Scoped, profile *sonar.QualityprofilesShownProfile, resp *http.Response) (*sonar.RulesSearch, error) {
	version := cache.EncodeParams(map[string]string{
		"rulesUpdatedAt":            profile.RulesUpdatedAt,
		"activeRuleCount":           strconv.FormatInt(profile.ActiveRuleCount, 10),
		"activeDeprecatedRuleCount": strconv.FormatInt(profile.ActiveDeprecatedRuleCount, 10),
	})

	var lifetime time.Duration
	if areQualityProfileRulesSettled(profile, resp) {
		lifetime = qualityProfileRulesLifetime
	}

	var incomplete *sonar.RulesSearch

	rules, err := cache.FetchVersion(ctx, scoped.Store, scoped.Key(qualityProfileRulesCacheNamespace, profile.Key), version, lifetime,
		func(ctx context.Context) (*sonar.RulesSearch, error) {
			rules, err := FetchAllQualityProfileRules(ctx, rulesClient, profile.Key)
			if err != nil {
				return nil, err
			}

			// Errors are never cached.
			if int64(len(rules.Rules)) != profile.ActiveRuleCount {
				incomplete = rules

				return nil, errIncompleteRules
			}

			return rules, nil
		})
	if errors.Is(err, errIncompleteRules) {
		return incomplete, nil
	}

	if err != nil {
		return nil, err
	}

	return rules, nil
}

// areQualityProfileRulesSettled reports whether the last rule update of
// profile is older than qualityProfileRulesSettleTime, according to the clock
// of the server that sent resp.
func areQualityProfileRulesSettled(profile *sonar.QualityprofilesShownProfile, resp *http.Response) bool {
	updatedAt := helpers.StringToMetaTime(&profile.RulesUpdatedAt)
	if updatedAt == nil || resp == nil {
		return false
	}

	now, err := http.ParseTime(resp.Header.Get("Date"))

	return err == nil && now.Sub(updatedAt.Time) >= qualityProfileRulesSettleTime
}

// NewCachedRulesClient decorates client with scoped, so that updating or
// deleting a rule invalidates the cached rules of the Quality Profiles, or
// returns client as-is when scoped does not cache.
func NewCachedRulesClient(client RulesClient, scoped cache.Scoped) RulesClient {
	if !scoped.Enabled() {
		return client
	}

	return &cachedRulesClient{RulesClient: client, cache: scoped}
}

// cachedRulesClient is a RulesClient that invalidates the cached rules of the
// Quality Profiles on every rule write that can affect them.
type cachedRulesClient struct {
	RulesClient

	// cache holds the datasets of the embedded client's connection.
	cache cache.Scoped
}

// Update updates a rule, then invalidates the rules of the Quality Profiles.
func (c *cachedRulesClient) Update(ctx context.Context, opt *sonar.RulesUpdateOptions) (*sonar.RulesUpdate, *http.Response, error) {
	defer c.cache.Invalidate(qualityProfileRulesCacheNamespace)

	return c.RulesClient.Update(ctx, opt)
}

// Delete deletes a rule, then invalidates the rules of the Quality Profiles.
func (c *cachedRulesClient) Delete(ctx context.Context, opt *sonar.RulesDeleteOptions) (*http.Response, error) {
	defer c.cache.Invalidate(qualityProfileRulesCacheNamespace)

	return c.RulesClient.Delete(ctx, opt)
}
