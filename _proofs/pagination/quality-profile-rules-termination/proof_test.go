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

package qualityprofilerulestermination

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
)

// rulesClient serves rules/search from a model: total is the Total it
// reports, pages the number of rules on each page, after which pages are
// empty.
type rulesClient struct {
	instance.RulesClient

	total int64
	pages []int
	calls int
}

func (c *rulesClient) Search(_ context.Context, opt *sonar.RulesSearchOptions) (*sonar.RulesSearch, *http.Response, error) {
	c.calls++
	if c.calls > 10000 {
		return nil, nil, fmt.Errorf("budget exhausted")
	}

	result := &sonar.RulesSearch{Paging: sonar.Paging{PageIndex: opt.Page, PageSize: opt.PageSize, Total: c.total}}

	if int(opt.Page) <= len(c.pages) {
		for i := range c.pages[opt.Page-1] {
			result.Rules = append(result.Rules, sonar.RulesDetails{Key: fmt.Sprintf("r%d-%d", opt.Page, i)})
		}
	}

	return result, &http.Response{Body: http.NoBody}, nil
}

func TestProof(t *testing.T) {
	r := rand.New(rand.NewPCG(15, 15))

	for range 5000 {
		client := &rulesClient{total: r.Int64N(40) - 5}
		for range r.IntN(8) {
			client.pages = append(client.pages, r.IntN(12))
		}

		_, err := instance.FetchAllQualityProfileRules(context.Background(), client, "qp")

		// Every page but the last adds at least one rule, and rules stop
		// being requested once Total is reached: at most max(T, 0) + 1 calls.
		if bound := max(int(client.total), 0) + 1; err != nil || client.calls > bound {
			t.Fatalf("total=%d pages=%v: %d calls (bound %d), err=%v", client.total, client.pages, client.calls, bound, err)
		}
	}
}
