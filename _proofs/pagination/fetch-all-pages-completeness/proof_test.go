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

package fetchallpagescompleteness

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/common"
)

// server returns a fetcher over dataset honouring page and page size, with
// page sizes clamped to limit, like SonarQube's maximum page size.
func server(dataset []int, limit int64, calls *int64) common.PageFetcher[int] {
	return func(_ context.Context, page sonar.PaginationArgs) ([]int, sonar.Paging, error) {
		*calls++

		size := min(page.PageSize, limit)
		start := min((page.Page-1)*size, int64(len(dataset)))
		end := min(page.Page*size, int64(len(dataset)))

		return dataset[start:end], sonar.Paging{PageIndex: page.Page, PageSize: size, Total: int64(len(dataset))}, nil
	}
}

func TestFetchAllPages(t *testing.T) {
	r := rand.New(rand.NewPCG(13, 13))

	for range 5000 {
		dataset := make([]int, r.IntN(60))
		for i := range dataset {
			dataset[i] = r.IntN(1000)
		}

		pageSize, limit := 1+r.Int64N(20), 1+r.Int64N(20)

		var calls int64

		got, err := common.FetchAllPages(context.Background(), pageSize, server(dataset, limit, &calls))
		if err != nil {
			t.Fatal(err)
		}

		size := min(pageSize, limit)
		wantCalls := max(1, (int64(len(dataset))+size-1)/size)

		if got == nil || !slices.Equal(got, dataset) || calls != wantCalls {
			t.Fatalf("n=%d size=%d: got %d items in %d calls, want %d in %d", len(dataset), size, len(got), calls, len(dataset), wantCalls)
		}
	}
}

func TestFindInPages(t *testing.T) {
	r := rand.New(rand.NewPCG(14, 14))

	for range 5000 {
		dataset := make([]int, r.IntN(60))
		for i := range dataset {
			dataset[i] = r.IntN(10)
		}

		pageSize := 1 + r.Int64N(20)
		target := r.IntN(10)

		var calls int64

		got, found, err := common.FindInPages(context.Background(), pageSize, server(dataset, pageSize, &calls), func(v int) bool { return v == target })
		if err != nil {
			t.Fatal(err)
		}

		index := slices.Index(dataset, target)

		wantCalls := max(1, (int64(len(dataset))+pageSize-1)/pageSize)
		if index >= 0 {
			wantCalls = int64(index)/pageSize + 1
		}

		if found != (index >= 0) || (found && got != target) || calls != wantCalls {
			t.Fatalf("target %d at %d: found=%v got=%d calls=%d want %d", target, index, found, got, calls, wantCalls)
		}
	}
}
