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

package alm

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv1 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	fakekube "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/crossplane/provider-sonarqube/apis/integration/v1alpha1"
	apisv1alpha1 "github.com/crossplane/provider-sonarqube/apis/v1alpha1"
	"github.com/crossplane/provider-sonarqube/internal/fake"
	"github.com/crossplane/provider-sonarqube/internal/helpers"
)

const (
	// testKey is the key of the ALM setting under test.
	testKey = "alm-main"
	// testRenamedKey is the key the ALM setting is renamed to.
	testRenamedKey = "alm-renamed"
	// testURL is the URL of the ALM.
	testURL = "https://alm.example.com"
	// testClientID is the client ID of the ALM application.
	testClientID = "client-id"
	// testAppID is the GitHub App ID.
	testAppID = "123456"
	// testWorkspace is the Bitbucket Cloud workspace.
	testWorkspace = "workspace"
	// testNamespace is the namespace of the resource under test.
	testNamespace = "default"
	// credentialsSecret is the Secret holding the referenced credentials.
	credentialsSecret = "credentials"
	// connectionSecret is the connection secret of the resource.
	connectionSecret = "connection"
)

// fixture is a kind under test with a resource of that kind and the calls
// expected for it.
type fixture[T resource.ModernManaged] struct {
	kind kind[T]
	// newResource returns a resource without external name, referencing every
	// credential of the kind in credentialsSecret.
	newResource func() T
	// refs returns the credential references of the resource by connection
	// key.
	refs func(mg T) map[string]**xpv1.LocalSecretKeySelector
	// setKey changes the desired key of the resource.
	setKey func(mg T, key string)
	// status returns the observation in the status of the resource.
	status func(mg T) any
	// definitions are the definitions matching the resource.
	definitions sonar.AlmSettingsListDefinitions
	// drifted are definitions with the key of the resource and one other
	// field differing from its spec, by field name.
	drifted map[string]sonar.AlmSettingsListDefinitions
	// wantStatus is the status observed from definitions.
	wantStatus any
	// wantCreate are the options creating the ALM setting.
	wantCreate any
	// wantUpdate returns the options updating the ALM setting.
	wantUpdate func(newKey string) any
}

// settingsClient returns a client serving definitions, whose create and
// update methods pass their options to write and return its error.
func settingsClient(definitions *sonar.AlmSettingsListDefinitions, write func(options any) error) *fake.MockALMSettingsClient {
	respond := func(options any) (*http.Response, error) {
		err := write(options)
		if err != nil {
			return nil, err
		}

		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	}

	return &fake.MockALMSettingsClient{
		ListDefinitionsFn: func() (*sonar.AlmSettingsListDefinitions, *http.Response, error) {
			return definitions, &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		},
		CreateAzureFn:          func(opt *sonar.AlmSettingsCreateAzureOptions) (*http.Response, error) { return respond(opt) },
		UpdateAzureFn:          func(opt *sonar.AlmSettingsUpdateAzureOptions) (*http.Response, error) { return respond(opt) },
		CreateBitbucketFn:      func(opt *sonar.AlmSettingsCreateBitbucketOptions) (*http.Response, error) { return respond(opt) },
		UpdateBitbucketFn:      func(opt *sonar.AlmSettingsUpdateBitbucketOptions) (*http.Response, error) { return respond(opt) },
		CreateBitbucketCloudFn: func(opt *sonar.AlmSettingsCreateBitbucketCloudOptions) (*http.Response, error) { return respond(opt) },
		UpdateBitbucketCloudFn: func(opt *sonar.AlmSettingsUpdateBitbucketCloudOptions) (*http.Response, error) { return respond(opt) },
		CreateGithubFn:         func(opt *sonar.AlmSettingsCreateGithubOptions) (*http.Response, error) { return respond(opt) },
		UpdateGithubFn:         func(opt *sonar.AlmSettingsUpdateGithubOptions) (*http.Response, error) { return respond(opt) },
		CreateGitlabFn:         func(opt *sonar.AlmSettingsCreateGitlabOptions) (*http.Response, error) { return respond(opt) },
		UpdateGitlabFn:         func(opt *sonar.AlmSettingsUpdateGitlabOptions) (*http.Response, error) { return respond(opt) },
	}
}

// secretValue returns the test value of the credential with the given
// connection key. It contains characters that are escaped in URLs.
func secretValue(connectionKey string) string {
	return connectionKey + " value/1"
}

// secret returns a Secret of the test namespace.
func secret(name string, data map[string][]byte) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace}, Data: data}
}

// ref returns a reference to a key of credentialsSecret.
func ref(key string) *xpv1.LocalSecretKeySelector {
	return &xpv1.LocalSecretKeySelector{LocalSecretReference: xpv1.LocalSecretReference{Name: credentialsSecret}, Key: key}
}

// objectMeta returns the metadata of the resource under test.
func objectMeta() metav1.ObjectMeta {
	return metav1.ObjectMeta{Name: "test-alm", Namespace: testNamespace, UID: "alm-uid"}
}

// newKube returns a Kubernetes client builder knowing every type the
// controllers use.
func newKube(t *testing.T) *fakekube.ClientBuilder {
	t.Helper()

	scheme := runtime.NewScheme()

	err := errors.Join(corev1.AddToScheme(scheme), v1alpha1.SchemeBuilder.AddToScheme(scheme), apisv1alpha1.SchemeBuilder.AddToScheme(scheme))
	if err != nil {
		t.Fatalf("AddToScheme() unexpected error: %v", err)
	}

	return fakekube.NewClientBuilder().WithScheme(scheme)
}

// checkError checks that err contains want, or is nil when want is empty.
func checkError(t *testing.T, err error, want string) {
	t.Helper()

	switch {
	case want == "" && err != nil:
		t.Fatalf("unexpected error: %v", err)
	case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
		t.Fatalf("error = %v, want it to contain %q", err, want)
	}
}

// credentialData returns the value of every credential by connection key.
func (f fixture[T]) credentialData() map[string][]byte {
	data := map[string][]byte{}
	for key := range f.refs(f.newResource()) {
		data[key] = []byte(secretValue(key))
	}

	return data
}

// existing returns a resource with an external name and a connection secret.
func (f fixture[T]) existing() T {
	mg := f.newResource()
	meta.SetExternalName(mg, testKey)
	mg.SetWriteConnectionSecretToReference(&xpv1.LocalSecretReference{Name: connectionSecret})

	return mg
}

// external returns an external client of the kind under test.
func (f fixture[T]) external(kube client.Client, settings *fake.MockALMSettingsClient) *external[T] {
	return &external[T]{kind: f.kind, kubeClient: kube, settingsClient: settings}
}

// noWrite fails the test when an ALM setting is written.
func noWrite(t *testing.T) func(any) error {
	t.Helper()

	return func(options any) error {
		t.Errorf("unexpected write: %+v", options)

		return nil
	}
}

// run runs every test against the kind of the fixture.
func (f fixture[T]) run(t *testing.T) {
	t.Helper()

	t.Run(f.kind.gvk.Kind, func(t *testing.T) {
		t.Parallel()

		t.Run("Observe", f.testObserve)
		t.Run("ObserveDrift", f.testObserveDrift)
		t.Run("ObserveErrors", f.testObserveErrors)
		t.Run("InvalidCredentials", f.testInvalidCredentials)
		t.Run("Create", f.testCreate)
		t.Run("Update", f.testUpdate)
		t.Run("UpdateRename", f.testUpdateRename)
		t.Run("WriteErrors", f.testWriteErrors)
		t.Run("Delete", f.testDelete)
		t.Run("Connect", f.testConnect)
		t.Run("SetupGated", f.testSetupGated)
	})
}

// testObserve tests observing missing and up to date ALM settings.
func (f fixture[T]) testObserve(t *testing.T) {
	t.Parallel()

	kube := newKube(t).WithObjects(secret(credentialsSecret, f.credentialData()), secret(connectionSecret, f.credentialData())).Build()

	missingName, err := f.external(kube, &fake.MockALMSettingsClient{}).Observe(context.Background(), f.newResource())
	checkError(t, err, "")

	if diff := cmp.Diff(managed.ExternalObservation{}, missingName); diff != "" {
		t.Errorf("Observe() without external name mismatch (-want +got):\n%s", diff)
	}

	notFound, err := f.external(kube, settingsClient(&sonar.AlmSettingsListDefinitions{}, noWrite(t))).Observe(context.Background(), f.existing())
	checkError(t, err, "")

	if diff := cmp.Diff(managed.ExternalObservation{}, notFound); diff != "" {
		t.Errorf("Observe() without definition mismatch (-want +got):\n%s", diff)
	}

	existing := f.existing()

	got, err := f.external(kube, settingsClient(&f.definitions, noWrite(t))).Observe(context.Background(), existing)
	checkError(t, err, "")

	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ConnectionDetails: managed.ConnectionDetails{}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Observe() mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(f.wantStatus, f.status(existing)); diff != "" {
		t.Errorf("Observe() status mismatch (-want +got):\n%s", diff)
	}

	if reason := existing.GetCondition(xpv1.TypeReady).Reason; reason != xpv1.ReasonAvailable {
		t.Errorf("Observe() ready reason = %q, want %q", reason, xpv1.ReasonAvailable)
	}
}

// testObserveDrift tests that every difference between the desired and the
// observed state makes the resource out of date.
func (f fixture[T]) testObserveDrift(t *testing.T) {
	t.Parallel()

	type drift struct {
		mg          T
		definitions sonar.AlmSettingsListDefinitions
		// saved is the data of the connection secret, nil when it is missing.
		saved map[string][]byte
	}

	noSecretRef := f.existing()
	noSecretRef.SetWriteConnectionSecretToReference(nil)

	emptySecretRef := f.existing()
	emptySecretRef.SetWriteConnectionSecretToReference(&xpv1.LocalSecretReference{})

	renamed := f.existing()
	f.setKey(renamed, testRenamedKey)

	cases := map[string]drift{
		"MissingConnectionSecret":  {mg: f.existing(), definitions: f.definitions},
		"NoConnectionSecretRef":    {mg: noSecretRef, definitions: f.definitions, saved: f.credentialData()},
		"EmptyConnectionSecretRef": {mg: emptySecretRef, definitions: f.definitions, saved: f.credentialData()},
		"Key":                      {mg: renamed, definitions: f.definitions, saved: f.credentialData()},
	}

	for field, definitions := range f.drifted {
		cases["Field"+field] = drift{mg: f.existing(), definitions: definitions, saved: f.credentialData()}
	}

	for key := range f.credentialData() {
		changed := f.credentialData()
		changed[key] = []byte("old")
		cases["Changed_"+key] = drift{mg: f.existing(), definitions: f.definitions, saved: changed}

		unsaved := f.credentialData()
		delete(unsaved, key)
		cases["Unsaved_"+key] = drift{mg: f.existing(), definitions: f.definitions, saved: unsaved}
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kube := newKube(t).WithObjects(secret(credentialsSecret, f.credentialData()))
			if tc.saved != nil {
				kube = kube.WithObjects(secret(connectionSecret, tc.saved))
			}

			got, err := f.external(kube.Build(), settingsClient(&tc.definitions, noWrite(t))).Observe(context.Background(), tc.mg)
			checkError(t, err, "")

			want := managed.ExternalObservation{ResourceExists: true, ConnectionDetails: managed.ConnectionDetails{}}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Observe() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// testObserveErrors tests that failures to read the definitions or the
// connection secret are reported.
func (f fixture[T]) testObserveErrors(t *testing.T) {
	t.Parallel()

	objects := []client.Object{secret(credentialsSecret, f.credentialData()), secret(connectionSecret, f.credentialData())}

	settings := &fake.MockALMSettingsClient{ListDefinitionsFn: func() (*sonar.AlmSettingsListDefinitions, *http.Response, error) {
		return nil, nil, errors.New("api list failed")
	}}

	_, err := f.external(newKube(t).WithObjects(objects...).Build(), settings).Observe(context.Background(), f.existing())
	checkError(t, err, "cannot list ALM settings definitions from SonarQube API")

	forbidden := newKube(t).WithObjects(objects...).WithInterceptorFuncs(interceptor.Funcs{
		Get: func(ctx context.Context, kube client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if key.Name == connectionSecret {
				return apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, key.Name, errors.New("denied"))
			}

			return kube.Get(ctx, key, obj, opts...)
		},
	}).Build()

	_, err = f.external(forbidden, settingsClient(&f.definitions, noWrite(t))).Observe(context.Background(), f.existing())
	checkError(t, err, "cannot get saved ")
}

// testInvalidCredentials tests that a credential that is missing, or empty
// while required, fails every operation before SonarQube is called.
func (f fixture[T]) testInvalidCredentials(t *testing.T) {
	t.Parallel()

	for _, cred := range f.kind.credentials(f.newResource()) {
		dangling := f.existing()
		*f.refs(dangling)[cred.connectionKey] = ref("missing")

		data := f.credentialData()
		data[cred.connectionKey] = []byte{}

		cases := map[string]struct {
			mg      T
			data    map[string][]byte
			wantErr string
		}{
			"Dangling": {mg: dangling, data: f.credentialData(), wantErr: "cannot get " + cred.label + " from secret reference"},
		}

		if !cred.optional {
			unset := f.existing()
			*f.refs(unset)[cred.connectionKey] = nil

			cases["Unset"] = struct {
				mg      T
				data    map[string][]byte
				wantErr string
			}{mg: unset, data: f.credentialData(), wantErr: "cannot get " + cred.label + " from secret reference"}
			cases["Empty"] = struct {
				mg      T
				data    map[string][]byte
				wantErr string
			}{mg: f.existing(), data: data, wantErr: cred.label + " is empty"}
		}

		for name, tc := range cases {
			t.Run(cred.connectionKey+name, func(t *testing.T) {
				t.Parallel()

				kube := newKube(t).WithObjects(secret(credentialsSecret, tc.data)).Build()
				e := f.external(kube, settingsClient(nil, noWrite(t)))

				_, err := e.Observe(context.Background(), tc.mg)
				checkError(t, err, tc.wantErr)

				_, err = e.Create(context.Background(), tc.mg)
				checkError(t, err, tc.wantErr)

				_, err = e.Update(context.Background(), tc.mg)
				checkError(t, err, tc.wantErr)
			})
		}
	}
}

// connectionDetails returns the credentials as connection details.
func (f fixture[T]) connectionDetails() managed.ConnectionDetails {
	return managed.ConnectionDetails(f.credentialData())
}

// testCreate tests the options, connection details and external name of a
// creation.
func (f fixture[T]) testCreate(t *testing.T) {
	t.Parallel()

	var written []any

	kube := newKube(t).WithObjects(secret(credentialsSecret, f.credentialData())).Build()
	mg := f.newResource()

	got, err := f.external(kube, settingsClient(nil, func(options any) error {
		written = append(written, options)

		return nil
	})).Create(context.Background(), mg)
	checkError(t, err, "")

	if diff := cmp.Diff([]any{f.wantCreate}, written); diff != "" {
		t.Errorf("Create() options mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(managed.ExternalCreation{ConnectionDetails: f.connectionDetails()}, got); diff != "" {
		t.Errorf("Create() mismatch (-want +got):\n%s", diff)
	}

	if name := meta.GetExternalName(mg); name != testKey {
		t.Errorf("Create() external name = %q, want %q", name, testKey)
	}
}

// testUpdate tests the options and connection details of an update keeping
// the key, and that an update requires an external name.
func (f fixture[T]) testUpdate(t *testing.T) {
	t.Parallel()

	var written []any

	kube := newKube(t).WithObjects(secret(credentialsSecret, f.credentialData())).Build()
	e := f.external(kube, settingsClient(nil, func(options any) error {
		written = append(written, options)

		return nil
	}))

	_, err := e.Update(context.Background(), f.newResource())
	checkError(t, err, "external name is not set for "+f.kind.gvk.Kind+" resource test-alm")

	got, err := e.Update(context.Background(), f.existing())
	checkError(t, err, "")

	if diff := cmp.Diff([]any{f.wantUpdate("")}, written); diff != "" {
		t.Errorf("Update() options mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(managed.ExternalUpdate{ConnectionDetails: f.connectionDetails()}, got); diff != "" {
		t.Errorf("Update() mismatch (-want +got):\n%s", diff)
	}
}

// testUpdateRename tests that changing the key renames the ALM setting and
// persists the new external name.
func (f fixture[T]) testUpdateRename(t *testing.T) {
	t.Parallel()

	var written []any

	mg := f.existing()
	f.setKey(mg, testRenamedKey)

	settings := settingsClient(nil, func(options any) error {
		written = append(written, options)

		return nil
	})
	credentials := secret(credentialsSecret, f.credentialData())
	kube := newKube(t).WithObjects(credentials, mg).Build()

	stored, ok := mg.DeepCopyObject().(T)
	if !ok {
		t.Fatalf("DeepCopyObject() returned an unexpected type for %T", mg)
	}

	err := kube.Get(context.Background(), client.ObjectKeyFromObject(mg), stored)
	checkError(t, err, "")

	got, err := f.external(kube, settings).Update(context.Background(), stored)
	checkError(t, err, "")

	if diff := cmp.Diff([]any{f.wantUpdate(testRenamedKey)}, written); diff != "" {
		t.Errorf("Update() options mismatch (-want +got):\n%s", diff)
	}

	if diff := cmp.Diff(managed.ExternalUpdate{ConnectionDetails: f.connectionDetails()}, got); diff != "" {
		t.Errorf("Update() mismatch (-want +got):\n%s", diff)
	}

	err = kube.Get(context.Background(), client.ObjectKeyFromObject(mg), stored)
	checkError(t, err, "")

	if name := meta.GetExternalName(stored); name != testRenamedKey {
		t.Errorf("Update() persisted external name = %q, want %q", name, testRenamedKey)
	}

	// The resource is unknown to this client, so persisting the name fails.
	unsaved := f.existing()
	f.setKey(unsaved, testRenamedKey)

	_, err = f.external(newKube(t).WithObjects(secret(credentialsSecret, f.credentialData())).Build(), settings).Update(context.Background(), unsaved)
	checkError(t, err, "cannot update external name annotation after key change")
}

// testWriteErrors tests that write failures are reported without the
// credentials the SDK puts in the request URL, as crossplane-runtime
// publishes errors to conditions, events and logs.
func (f fixture[T]) testWriteErrors(t *testing.T) {
	t.Parallel()

	query := url.Values{}
	for key, value := range f.credentialData() {
		query.Set(key, string(value))
	}

	settings := settingsClient(nil, func(any) error {
		return &url.Error{Op: http.MethodPost, URL: "https://sonarqube.example.com/api?" + query.Encode(), Err: errors.New("connection refused")}
	})
	e := f.external(newKube(t).WithObjects(secret(credentialsSecret, f.credentialData())).Build(), settings)

	_, createErr := e.Create(context.Background(), f.newResource())
	checkError(t, createErr, "cannot create "+f.kind.gvk.Kind+" resource in SonarQube API")

	_, updateErr := e.Update(context.Background(), f.existing())
	checkError(t, updateErr, "cannot update "+f.kind.gvk.Kind+" resource in SonarQube API")

	for _, err := range []error{createErr, updateErr} {
		for _, value := range f.credentialData() {
			if strings.Contains(err.Error(), string(value)) || strings.Contains(err.Error(), url.QueryEscape(string(value))) {
				t.Errorf("error leaks a credential: %v", err)
			}
		}
	}
}

// testDelete tests deletions, and that none is sent without external name.
func (f fixture[T]) testDelete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mg       T
		err      error
		wantErr  string
		wantKeys []string
	}{
		"MissingExternalName": {mg: f.newResource()},
		"Success":             {mg: f.existing(), wantKeys: []string{testKey}},
		"Error": {
			mg:       f.existing(),
			err:      errors.New("api delete failed"),
			wantErr:  "cannot delete " + f.kind.gvk.Kind + " resource in SonarQube API",
			wantKeys: []string{testKey},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var keys []string

			e := f.external(nil, &fake.MockALMSettingsClient{DeleteFn: func(opt *sonar.AlmSettingsDeleteOptions) (*http.Response, error) {
				keys = append(keys, opt.Key)

				if tc.err != nil {
					return nil, tc.err
				}

				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			}})

			_, err := e.Delete(context.Background(), tc.mg)
			checkError(t, err, tc.wantErr)

			if !slices.Equal(keys, tc.wantKeys) {
				t.Errorf("Delete() deleted %v, want %v", keys, tc.wantKeys)
			}

			if reason := tc.mg.GetCondition(xpv1.TypeReady).Reason; reason != xpv1.ReasonDeleting {
				t.Errorf("Delete() ready reason = %q, want %q", reason, xpv1.ReasonDeleting)
			}

			checkError(t, e.Disconnect(context.Background()), "")
		})
	}
}

// testConnect tests connecting with missing and valid ProviderConfigs.
func (f fixture[T]) testConnect(t *testing.T) {
	t.Parallel()

	kube := newKube(t).WithObjects(
		secret(credentialsSecret, map[string][]byte{"token": []byte("provider-token")}),
		&apisv1alpha1.ProviderConfig{
			ObjectMeta: metav1.ObjectMeta{Name: "pc", Namespace: testNamespace},
			Spec: apisv1alpha1.ProviderConfigSpec{
				BaseURL: "http://localhost:9000",
				Token: &apisv1alpha1.ProviderCredentials{
					Source: xpv1.CredentialsSourceSecret,
					CommonCredentialSelectors: xpv1.CommonCredentialSelectors{
						SecretRef: &xpv1.SecretKeySelector{SecretReference: xpv1.SecretReference{Name: credentialsSecret, Namespace: testNamespace}, Key: "token"},
					},
				},
			},
		},
	).Build()
	c := &connector[T]{
		kind:  f.kind,
		kube:  kube,
		usage: resource.NewProviderConfigUsageTracker(kube, &apisv1alpha1.ProviderConfigUsage{}),
	}

	mg := f.newResource()

	_, err := c.Connect(context.Background(), mg)
	checkError(t, err, errTrackPCUsage)

	mg.SetProviderConfigReference(&xpv1.ProviderConfigReference{Name: "missing", Kind: "ProviderConfig"})

	_, err = c.Connect(context.Background(), mg)
	checkError(t, err, errGetPC)

	mg.SetProviderConfigReference(&xpv1.ProviderConfigReference{Name: "pc", Kind: "ProviderConfig"})

	got, err := c.Connect(context.Background(), mg)
	checkError(t, err, "")

	if e, ok := got.(*external[T]); !ok || e.settingsClient == nil || e.kubeClient == nil || e.kind.gvk != f.kind.gvk {
		t.Errorf("Connect() = %#v, want a complete external client", got)
	}
}

// gate records the callbacks registered by GVK.
type gate map[schema.GroupVersionKind]func()

// Register records the callback of every GVK.
func (g gate) Register(callback func(), gvks ...schema.GroupVersionKind) {
	for _, gvk := range gvks {
		g[gvk] = callback
	}
}

// Set does nothing.
func (gate) Set(schema.GroupVersionKind, bool) bool {
	return false
}

// testSetupGated tests that the kind is registered with the gate, and that
// its callback panics when the setup fails.
func (f fixture[T]) testSetupGated(t *testing.T) {
	t.Parallel()

	registered := gate{}
	options := helpers.Options{Options: controller.DefaultOptions()}
	options.Gate = registered

	checkError(t, SetupGated(nil, options), "")

	callback, found := registered[f.kind.gvk]
	if !found || len(registered) != 5 {
		t.Fatalf("SetupGated() registered %v, want 5 kinds including %v", slices.Collect(maps.Keys(registered)), f.kind.gvk)
	}

	defer func() {
		if recover() == nil {
			t.Error("callback did not panic when the setup failed")
		}
	}()

	callback()
}
