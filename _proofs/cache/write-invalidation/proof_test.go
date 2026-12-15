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

package writeinvalidation

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// passThrough lists, per decorator, the methods of the decorated interface
// it does not override, each with the reason it needs no invalidation. See
// README.md for the argument behind every write listed here.
var passThrough = map[string]map[string]string{
	"cachedGroupsClient": {
		"GetGroup": "read", "SearchGroups": "read", "SearchGroupMemberships": "read",
		"CreateGroupMembership": "write: memberships are in no dataset",
		"DeleteGroupMembership": "write: memberships are in no dataset",
	},
	"cachedUsersClient": {"Get": "read", "Search": "read"},
	"cachedPermissionsClient": {
		"Groups": "read, cached by the dataset accessors", "Users": "read, cached by the dataset accessors",
	},
	"cachedPermissionsTemplatesClient": {
		"SearchTemplates": "read, cached by the dataset accessors",
		"TemplateGroups":  "read, cached by the dataset accessors",
		"TemplateUsers":   "read, cached by the dataset accessors",
	},
	"cachedQualityGateUsergroupAssociationClient": {
		"SearchGroups": "read, cached by the dataset accessors", "SearchUsers": "read, cached by the dataset accessors",
	},
	"cachedQualityProfileUsergroupAssociationClient": {
		"SearchGroups": "read, cached by the dataset accessors", "SearchUsers": "read, cached by the dataset accessors",
	},
	"cachedProjectsClient": {
		"GetContainsAiCode": "read", "Search": "read", "SearchMyProjects": "read", "SearchMyScannableProjects": "read",
		"SetContainsAiCode": "write: the AI code flag is in no dataset",
	},
	"cachedQualityGatesClient": {
		"GetByProject": "read", "List": "read", "ProjectStatus": "read", "Search": "read",
		"SearchGroups": "read", "SearchUsers": "read", "Show": "read",
		"Assign": "write: gate assignment is in no dataset", "Unassign": "write: gate assignment is in no dataset",
		"Create": "write: new gate, see A1", "Copy": "write: new gate, see A1",
		"CreateCondition": "write: conditions are in no dataset", "UpdateCondition": "write: conditions are in no dataset",
		"DeleteCondition":    "write: conditions are in no dataset",
		"SetAiCodeAssurance": "write: in no dataset", "SetDefault": "write: in no dataset",
	},
	"cachedQualityProfilesClient": {
		"Backup": "read", "Changelog": "read", "Compare": "read", "Inheritance": "read", "Projects": "read",
		"Search": "read", "SearchGroups": "read", "SearchUsers": "read", "Show": "read",
		"ActivateRule": "write: rules are in no dataset", "ActivateRules": "write: rules are in no dataset",
		"DeactivateRule": "write: rules are in no dataset", "DeactivateRules": "write: rules are in no dataset",
		"AddProject": "write: profile assignment is in no dataset", "RemoveProject": "write: profile assignment is in no dataset",
		"ChangeParent": "write: inheritance is in no dataset", "SetDefault": "write: in no dataset",
		"Create": "write: new profile, see A1", "Copy": "write: new profile, see A1",
		"Restore": "write: new profile (A1) or rules of an existing one",
	},
	"cachedApplicationsClient": {
		"SearchAllProjects": "read", "SearchProjects": "read", "Show": "read", "ShowLeak": "read",
		"AddProject": "write: membership is in no dataset", "RemoveProject": "write: membership is in no dataset",
		"CreateBranch": "write: branches are in no dataset", "UpdateBranch": "write: branches are in no dataset",
		"DeleteBranch": "write: branches are in no dataset", "Refresh": "write: in no dataset",
		"SetTags": "write: tags are in no dataset", "Update": "write: name and description are in no dataset",
	},
	"cachedPortfoliosClient": {
		"Applications": "read", "List": "read", "MoveOptions": "read", "Projects": "read", "ProjectsStatus": "read",
		"Search": "read", "Show": "read", "SubPortfolios": "read",
		"AddApplication": "write: membership is in no dataset", "AddApplicationBranch": "write: membership is in no dataset",
		"AddPortfolio": "write: membership is in no dataset", "AddProject": "write: membership is in no dataset",
		"AddProjectBranch": "write: membership is in no dataset", "RemoveApplication": "write: membership is in no dataset",
		"RemoveApplicationBranch": "write: membership is in no dataset", "RemovePortfolio": "write: membership is in no dataset",
		"RemoveProject": "write: membership is in no dataset", "RemoveProjectBranch": "write: membership is in no dataset",
		"Move": "write: hierarchy is in no dataset", "Refresh": "write: in no dataset",
		"SetManualMode": "write: selection mode is in no dataset", "SetNoneMode": "write: selection mode is in no dataset",
		"SetRegexpMode": "write: selection mode is in no dataset", "SetRemainingProjectsMode": "write: selection mode is in no dataset",
		"SetTagsMode": "write: selection mode is in no dataset", "Update": "write: name and description are in no dataset",
	},
	"cachedALMSettingsClient": {
		"GetBinding": "read", "CountBinding": "read", "List": "read", "Validate": "read",
		"SetGithubBinding": "write: bindings are not in the definitions", "SetGitlabBinding": "write: bindings are not in the definitions",
		"SetAzureBinding": "write: bindings are not in the definitions", "SetBitbucketBinding": "write: bindings are not in the definitions",
		"SetBitbucketCloudBinding": "write: bindings are not in the definitions", "DeleteBinding": "write: bindings are not in the definitions",
	},
}

type pkgInfo struct {
	interfaces map[string]*ast.InterfaceType
	methods    map[string]map[string]*ast.FuncDecl
	decorators map[string]string // decorator type -> embedded interface
}

func load(t *testing.T, dir string) pkgInfo {
	t.Helper()

	info := pkgInfo{interfaces: map[string]*ast.InterfaceType{}, methods: map[string]map[string]*ast.FuncDecl{}, decorators: map[string]string{}}

	pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				switch decl := decl.(type) {
				case *ast.GenDecl:
					for _, spec := range decl.Specs {
						typeSpec, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}

						switch typ := typeSpec.Type.(type) {
						case *ast.InterfaceType:
							info.interfaces[typeSpec.Name.Name] = typ
						case *ast.StructType:
							if !strings.HasPrefix(typeSpec.Name.Name, "cached") {
								continue
							}

							for _, field := range typ.Fields.List {
								if ident, ok := field.Type.(*ast.Ident); ok && len(field.Names) == 0 {
									info.decorators[typeSpec.Name.Name] = ident.Name
								}
							}
						}
					}
				case *ast.FuncDecl:
					if decl.Recv == nil {
						continue
					}

					recv := decl.Recv.List[0].Type
					if star, ok := recv.(*ast.StarExpr); ok {
						recv = star.X
					}

					name := recv.(*ast.Ident).Name
					if info.methods[name] == nil {
						info.methods[name] = map[string]*ast.FuncDecl{}
					}

					info.methods[name][decl.Name.Name] = decl
				}
			}
		}
	}

	return info
}

// methodSet returns the methods of the named interface, following embedded
// interfaces of the same package.
func (p pkgInfo) methodSet(t *testing.T, name string) []string {
	t.Helper()

	iface, ok := p.interfaces[name]
	if !ok {
		t.Fatalf("interface %s not found", name)
	}

	var methods []string

	for _, field := range iface.Methods.List {
		if len(field.Names) == 0 {
			methods = append(methods, p.methodSet(t, field.Type.(*ast.Ident).Name)...)

			continue
		}

		for _, n := range field.Names {
			methods = append(methods, n.Name)
		}
	}

	return methods
}

// calls reports whether body calls a function or method named one of names.
func calls(node ast.Node, names ...string) bool {
	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && slices.Contains(names, sel.Sel.Name) {
				found = true
			}
		}

		return !found
	})

	return found
}

// invalidatesFirst reports whether the first statement of method defers an
// invalidation, directly or through a method of the decorator.
func (p pkgInfo) invalidatesFirst(decorator string, method *ast.FuncDecl) bool {
	if len(method.Body.List) == 0 {
		return false
	}

	deferStmt, ok := method.Body.List[0].(*ast.DeferStmt)
	if !ok {
		return false
	}

	if calls(deferStmt, "Invalidate", "InvalidateEntities") {
		return true
	}

	sel, ok := deferStmt.Call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	helper, ok := p.methods[decorator][sel.Sel.Name]

	return ok && calls(helper.Body, "Invalidate", "InvalidateEntities")
}

func TestProof(t *testing.T) {
	checked := 0

	for _, dir := range []string{"iam", "instance", "integration"} {
		info := load(t, filepath.Join("../../../internal/clients", dir))

		for decorator, iface := range info.decorators {
			allowed := passThrough[decorator]

			for _, method := range info.methodSet(t, iface) {
				checked++

				decl, overridden := info.methods[decorator][method]

				switch {
				case !overridden:
					if _, ok := allowed[method]; !ok {
						t.Errorf("%s.%s passes through without a reason: a write here leaves cached datasets stale", decorator, method)
					}
				case calls(decl.Body, "Fetch", "FetchWithResponse"):
					// cached read
				case !info.invalidatesFirst(decorator, decl):
					t.Errorf("%s.%s is overridden but does not defer an invalidation as its first statement", decorator, method)
				}
			}
		}
	}

	t.Logf("%d decorated methods checked", checked)
}
