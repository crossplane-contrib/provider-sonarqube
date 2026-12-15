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

package scopeinjectivity

import (
	"testing"

	"sigs.k8s.io/randfill"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
)

// fields returns the hashed fields of config.
func fields(config common.Config) [5]string {
	var username, password string
	if config.BasicAuth != nil {
		username, password = config.BasicAuth.Username, config.BasicAuth.Password
	}

	return [5]string{config.BaseURL, string(config.AuthType), config.Token, username, password}
}

func TestCounterexample(t *testing.T) {
	c1 := common.Config{BaseURL: "u", AuthType: common.BasicAuth, BasicAuth: &common.BasicAuthArgs{Username: "a\x00b", Password: "c"}}
	c2 := common.Config{BaseURL: "u", AuthType: common.BasicAuth, BasicAuth: &common.BasicAuthArgs{Username: "a", Password: "b\x00c"}}

	if cache.ScopeFromConfig(c1) == cache.ScopeFromConfig(c2) {
		t.Fatalf("distinct credentials %q and %q share the scope %s", fields(c1), fields(c2), cache.ScopeFromConfig(c1))
	}
}

func TestProof(t *testing.T) {
	values := []string{"", "a", "b", "\x00", "a\x00b"}
	authTypes := []common.AuthType{common.BasicAuth, common.PersonalAccessToken, "\x00"}

	filler := proofkit.NewFiller(11).Funcs(
		func(s *string, c randfill.Continue) { *s = values[c.Intn(len(values))] },
		func(a *common.AuthType, c randfill.Continue) { *a = authTypes[c.Intn(len(authTypes))] },
	)

	for range proofkit.Iterations {
		var c1, c2 common.Config

		filler.Fill(&c1)
		filler.Fill(&c2)

		if fields(c1) != fields(c2) && cache.ScopeFromConfig(c1) == cache.ScopeFromConfig(c2) {
			t.Fatalf("distinct connections %q and %q share a scope", fields(c1), fields(c2))
		}
	}
}
