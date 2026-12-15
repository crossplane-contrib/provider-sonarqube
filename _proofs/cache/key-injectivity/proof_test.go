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

package keyinjectivity

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"sigs.k8s.io/randfill"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/internal/clients/common/cache"
)

func TestEncodeParamsRoundTrip(t *testing.T) {
	special := []string{"", "a", "&", "=", "%", "\x00", "a=b&c"}

	filler := proofkit.NewFiller(10).Funcs(func(s *string, c randfill.Continue) { *s = special[c.Intn(len(special))] })

	for range proofkit.Iterations {
		var params map[string]string

		filler.Fill(&params)

		parsed, err := url.ParseQuery(cache.EncodeParams(params))
		if err != nil {
			t.Fatalf("%q: %v", params, err)
		}

		got := map[string]string{}
		for name, values := range parsed {
			got[name] = values[0]
		}

		if !maps.Equal(got, params) && !(len(got) == 0 && len(params) == 0) {
			t.Fatalf("round trip of %q gave %q", params, got)
		}
	}
}

func TestNamespacesHaveNoSeparator(t *testing.T) {
	found := 0

	for _, dir := range []string{"iam", "instance", "integration"} {
		pkgs, err := parser.ParseDir(token.NewFileSet(), filepath.Join("../../../internal/clients", dir), func(fi os.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		if err != nil {
			t.Fatal(err)
		}

		for _, pkg := range pkgs {
			ast.Inspect(pkg, func(node ast.Node) bool {
				spec, ok := node.(*ast.ValueSpec)
				if !ok {
					return true
				}

				for i, name := range spec.Names {
					if !strings.HasSuffix(name.Name, "CacheNamespace") || i >= len(spec.Values) {
						continue
					}

					lit, ok := spec.Values[i].(*ast.BasicLit)
					if !ok {
						t.Fatalf("%s is not a string literal", name.Name)
					}

					value, _ := strconv.Unquote(lit.Value)
					if strings.Contains(value, "\x00") {
						t.Fatalf("%s contains the key separator", name.Name)
					}

					found++
				}

				return true
			})
		}
	}

	if found == 0 {
		t.Fatal("no cache namespace found")
	}

	t.Logf("%d namespaces checked", found)
}
