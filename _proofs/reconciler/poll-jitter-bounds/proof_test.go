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

package polljitterbounds

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"
	_ "unsafe" // for go:linkname

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

//go:linkname pollJitterHook github.com/crossplane/provider-sonarqube/internal/helpers.pollJitterHook
func pollJitterHook(percentage int, minPollInterval time.Duration) managed.PollIntervalHook

// keep makes sure the helpers package, and pollJitterHook with it, is linked.
var keep = helpers.ReconcilerOptions

// interesting are interval values at the edges of the int64 range.
var interesting = []time.Duration{
	1, 2, 3, 10, 99, 100, 101,
	time.Second, 30 * time.Second, time.Minute, time.Hour,
	math.MaxInt64 / 2, math.MaxInt64/2 + 1, math.MaxInt64 - 2, math.MaxInt64 - 1, math.MaxInt64,
}

func pick(r *rand.Rand) time.Duration {
	if r.IntN(2) == 0 {
		return interesting[r.IntN(len(interesting))]
	}

	return time.Duration(r.Int64N(math.MaxInt64) + 1)
}

func TestProof(t *testing.T) {
	_ = keep
	r := rand.New(rand.NewPCG(9, 9))

	for range 200000 {
		percentage := 1 + r.IntN(helpers.MaxPollJitterPercentage)
		minimum := []time.Duration{0, pick(r)}[r.IntN(2)]
		interval := pick(r)
		spread := time.Duration(float64(interval) * float64(percentage) / 100)

		got := pollJitterHook(percentage, minimum)(nil, interval)

		switch {
		case got <= 0:
			t.Fatalf("p=%d min=%s interval=%d: non-positive %d", percentage, minimum, interval, got)
		case interval >= minimum && got < minimum:
			t.Fatalf("p=%d min=%d interval=%d: %d below minimum", percentage, minimum, interval, got)
		case got < interval-spread || got-interval > spread:
			t.Fatalf("p=%d min=%d interval=%d: %d outside ±%d", percentage, minimum, interval, got, spread)
		}
	}
}
