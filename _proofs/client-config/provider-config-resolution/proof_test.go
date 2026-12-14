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

package providerconfigresolution

import (
	"context"
	"fmt"
	"testing"

	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/randfill"

	"github.com/crossplane/provider-sonarqube/_proofs/internal/proofkit"
	"github.com/crossplane/provider-sonarqube/apis"
	iamv1alpha1 "github.com/crossplane/provider-sonarqube/apis/iam/v1alpha1"
	apisv1alpha1 "github.com/crossplane/provider-sonarqube/apis/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/clients/common"
)

const tenant = "tenant"

// world returns a fake cluster holding, in the tenant and the other
// namespace, a secret "s" with keys "k" and "token", and returns the
// namespaces of every Secret read.
func world(t *testing.T, kind string, spec apisv1alpha1.ProviderConfigSpec) (client.Client, *[]string) {
	t.Helper()

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	if err := apis.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	objects := []client.Object{
		&apisv1alpha1.ProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "pc", Namespace: tenant}, Spec: spec},
		&apisv1alpha1.ClusterProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "pc"}, Spec: spec},
	}
	for _, namespace := range []string{tenant, "other"} {
		objects = append(objects, &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "s", Namespace: namespace},
			Data:       map[string][]byte{"k": []byte("v"), "token": []byte("t")},
		})
	}

	var reads []string

	kube := interceptor.NewClient(fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build(), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, ok := obj.(*corev1.Secret); ok {
				reads = append(reads, key.Namespace)
			}

			return c.Get(ctx, key, obj, opts...)
		},
	})

	return kube, &reads
}

// managed returns a namespaced managed resource of the tenant referencing
// the provider config of the given kind.
func managed(kind string) *iamv1alpha1.Group {
	group := &iamv1alpha1.Group{ObjectMeta: metav1.ObjectMeta{Name: "g", Namespace: tenant}}
	group.SetProviderConfigReference(&xpv1.ProviderConfigReference{Kind: kind, Name: "pc"})

	return group
}

// fillSpec returns a filler producing provider config specs over small
// domains: credentials present or not, with a valid or invalid source, and
// selectors pointing to existing or missing secrets and keys, in or out of
// the tenant namespace.
func fillSpec() *randfill.Filler {
	sources := []xpv1.CredentialsSource{xpv1.CredentialsSourceSecret, xpv1.CredentialsSourceNone, ""}
	names := []string{"s", "missing"}
	keys := []string{"k", "token", "missing"}
	namespaces := []string{tenant, "other", ""}

	return proofkit.NewFiller(17).Funcs(
		func(source *xpv1.CredentialsSource, c randfill.Continue) { *source = sources[c.Intn(len(sources))] },
		func(selector *xpv1.SecretKeySelector, c randfill.Continue) {
			selector.Name, selector.Key, selector.Namespace = names[c.Intn(2)], keys[c.Intn(3)], namespaces[c.Intn(3)]
		},
	)
}

// baseURLs are valid and invalid base URLs: the SDK appends "/" and
// parses the result, which fails for the last two.
var baseURLs = []string{"https://sonarqube.example.com", "http://sonarqube:9000/", "", "http://[::1", "%zz"}

func TestCounterexample(t *testing.T) {
	spec := apisv1alpha1.ProviderConfigSpec{
		BaseURL: "http://[::1",
		Token: &apisv1alpha1.ProviderCredentials{
			Source: xpv1.CredentialsSourceSecret,
			CommonCredentialSelectors: xpv1.CommonCredentialSelectors{SecretRef: &xpv1.SecretKeySelector{
				SecretReference: xpv1.SecretReference{Name: "s", Namespace: tenant}, Key: "token",
			}},
		},
	}

	kube, _ := world(t, "ProviderConfig", spec)

	config, err := common.UseProviderConfig(context.Background(), kube, managed("ProviderConfig"))
	if err != nil {
		return
	}

	if panicked := mustNotPanic(func() { common.NewClient(*config) }); panicked != "" {
		t.Fatalf("baseUrl %q is accepted, then NewClient panics: %s", spec.BaseURL, panicked)
	}
}

func TestProof(t *testing.T) {
	filler := fillSpec()
	accepted := map[string]int{}

	defer func() { t.Logf("accepted configs: %v", accepted) }()

	for i := range 3000 {
		var spec apisv1alpha1.ProviderConfigSpec

		filler.Fill(&spec)

		spec.BaseURL = baseURLs[i%len(baseURLs)]

		for _, kind := range []string{"ProviderConfig", "ClusterProviderConfig"} {
			kube, reads := world(t, kind, spec)

			config, err := common.UseProviderConfig(context.Background(), kube, managed(kind))
			if err != nil {
				continue
			}

			accepted[kind+"/"+string(config.AuthType)]++

			if panicked := mustNotPanic(func() { common.NewClient(*config) }); panicked != "" {
				t.Fatalf("case %d, %s: accepted config %+v makes NewClient panic: %s", i, kind, spec, panicked)
			}

			if kind == "ProviderConfig" {
				for _, namespace := range *reads {
					if namespace != tenant {
						t.Fatalf("case %d: namespaced ProviderConfig read a Secret in %q", i, namespace)
					}
				}
			}
		}
	}
}

func mustNotPanic(f func()) (panicked string) {
	defer func() {
		if r := recover(); r != nil {
			panicked = fmt.Sprint(r)
		}
	}()

	f()

	return ""
}

// TestBasicAuthNamespaces enumerates the namespaces of the username and
// password selectors of a basic-auth ProviderConfig, which random specs
// rarely make valid.
func TestBasicAuthNamespaces(t *testing.T) {
	namespaces := []string{tenant, "other", ""}

	credentials := func(namespace string) *apisv1alpha1.ProviderCredentials {
		return &apisv1alpha1.ProviderCredentials{
			Source: xpv1.CredentialsSourceSecret,
			CommonCredentialSelectors: xpv1.CommonCredentialSelectors{SecretRef: &xpv1.SecretKeySelector{
				SecretReference: xpv1.SecretReference{Name: "s", Namespace: namespace}, Key: "k",
			}},
		}
	}

	for _, userNamespace := range namespaces {
		for _, passwordNamespace := range namespaces {
			spec := apisv1alpha1.ProviderConfigSpec{BaseURL: "https://sonarqube.example.com", Username: credentials(userNamespace), Password: credentials(passwordNamespace)}

			kube, reads := world(t, "ProviderConfig", spec)
			config, err := common.UseProviderConfig(context.Background(), kube, managed("ProviderConfig"))

			inTenant := userNamespace == tenant && passwordNamespace == tenant
			if (err == nil) != inTenant {
				t.Fatalf("username in %q, password in %q: err=%v", userNamespace, passwordNamespace, err)
			}

			for _, namespace := range *reads {
				if namespace != tenant {
					t.Fatalf("read a Secret in %q", namespace)
				}
			}

			if err == nil {
				if panicked := mustNotPanic(func() { common.NewClient(*config) }); panicked != "" {
					t.Fatal(panicked)
				}
			}
		}
	}
}
