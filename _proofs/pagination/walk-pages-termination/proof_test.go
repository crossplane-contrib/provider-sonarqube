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

package walkpagestermination

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/common"
)

// budget stops the fetcher once a run has clearly exceeded its bound.
const budget = 10000

// errBudget is returned by the fetcher once it is called budget times.
var errBudget = errors.New("budget exhausted")

func TestProof(t *testing.T) {
	totals := []int64{0, 1, 2, 7, 100, math.MaxInt64}
	sizes := []int64{-1, 1, 3, 100, math.MaxInt64 / 2, math.MaxInt64/2 + 1, math.MaxInt64}

	for _, total := range totals {
		for _, size := range sizes {
			calls := int64(0)

			fetch := func(_ context.Context, page sonar.PaginationArgs) ([]int, sonar.Paging, error) {
				calls++
				if calls > budget {
					return nil, sonar.Paging{}, errBudget
				}

				return []int{int(page.Page)}, sonar.Paging{PageIndex: page.Page, PageSize: size, Total: total}, nil
			}

			_, err := common.FetchAllPages(context.Background(), 100, fetch)

			// With a constant total T and page size s: max(1, ceil(T/s))
			// fetches for s >= 1, a single fetch and an error for s <= 0.
			bound := int64(1)
			if size >= 1 && total >= 1 {
				bound = (total-1)/size + 1
			}

			switch {
			case bound > budget:
				// Too many pages to tell from the budget; covered by smaller totals.
			case calls > bound:
				t.Errorf("Total=%d PageSize=%d: %d fetches (bound %d), err=%v", total, size, calls, bound, err)
			case size <= 0 && err == nil:
				t.Errorf("Total=%d PageSize=%d: unusable page size accepted", total, size)
			}
		}
	}
}
