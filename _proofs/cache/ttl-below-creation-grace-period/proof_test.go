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

package ttlbelowcreationgraceperiod

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// accepted reports whether the provider binary accepts the flags, that is
// whether it gets past flag validation to building the Kubernetes client,
// which fails without a kubeconfig.
func accepted(t *testing.T, binary string, flags ...string) bool {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	home := t.TempDir()
	cmd := exec.CommandContext(ctx, binary, flags...)
	// No kubeconfig and no in-cluster config: the provider cannot reach any
	// cluster, and stops at ctrl.GetConfig once the flags are validated.
	cmd.Env = []string{"HOME=" + home, "KUBECONFIG=" + filepath.Join(home, "none")}

	out, _ := cmd.CombinedOutput()

	switch {
	case strings.Contains(string(out), "Cannot get API server rest config"):
		return true
	case strings.Contains(string(out), "Invalid"):
		return false
	default:
		t.Fatalf("unexpected output for %v:\n%s", flags, out)

		return false
	}
}

func TestProof(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "provider")

	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "github.com/crossplane/provider-sonarqube/cmd/provider")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")

	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	if !accepted(t, binary, "--enable-observe-cache") {
		t.Fatal("defaults rejected")
	}

	for _, c := range []struct{ ttl, grace string }{
		{"20s", "5s"},
		{"20s", "20s"},
		{"1s", "0s"},
		{"29s", "10s"},
	} {
		if accepted(t, binary, "--enable-observe-cache", "--observe-cache-ttl="+c.ttl, "--creation-grace-period="+c.grace) {
			t.Errorf("accepted --observe-cache-ttl=%s with --creation-grace-period=%s: cached reads outlive the grace period", c.ttl, c.grace)
		}
	}

	for _, c := range []struct{ ttl, grace string }{
		{"20s", "30s"},
		{"4s", "5s"},
		{"50s", "1m"},
	} {
		if !accepted(t, binary, "--enable-observe-cache", "--observe-cache-ttl="+c.ttl, "--creation-grace-period="+c.grace) {
			t.Errorf("rejected --observe-cache-ttl=%s with --creation-grace-period=%s", c.ttl, c.grace)
		}
	}

	// A disabled cache leaves the grace period unconstrained.
	if !accepted(t, binary, "--creation-grace-period=0s") {
		t.Error("rejected a zero grace period with the cache disabled")
	}
}
