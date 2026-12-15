# Provider configs resolve to usable, namespace-confined connections

**Status:** PROVED. (1) was refuted before [#189](https://github.com/crossplane-contrib/provider-sonarqube/pull/189), which fixed it.
**Code:** `internal/clients/common/sonar.go:228-383` (`UseProviderConfig`,
`buildConfigFromSpec`, `determineAuthType`), `sonar.go:165` (`newClient`),
`internal/clients/common/kubernetes.go:88` (`GetTokenValueFromSecretInNamespace`)

## Statement

For every managed resource `m` and every `ProviderConfigSpec`:

1. *No panic:* if `UseProviderConfig` returns a config without error,
   `NewClient(config)` does not panic. `newClient` panics on an unknown auth
   type, on `BasicAuth` without credentials, and on any `sonar.NewClient`
   error, so any such config would fail every reconcile of `m`.
2. *Namespace confinement:* when `m` references a namespaced `ProviderConfig`
   in namespace `N`, every Secret read is in `N`, and a selector naming
   another namespace makes resolution fail.

## Proof

1. `determineAuthType` returns either an error or one of `PersonalAccessToken`
   and `BasicAuth`: `validateTokenAuth` returns only `PersonalAccessToken` or
   an error, `validateBasicAuth` only `BasicAuth` or an error, and the
   fallthrough returns an error. `buildConfigFromSpec` returns early on an
   error. For `BasicAuth`, it sets `config.BasicAuth` to a non-nil value
   before returning `nil`, and it never returns `nil` for any other type. So
   a returned config has `AuthType ∈ {BasicAuth, PersonalAccessToken}`, and
   `BasicAuth ≠ nil` when `AuthType = BasicAuth`. Neither of `newClient`'s
   auth `panic` branches is reachable.

   Its third panic, on a `sonar.NewClient` error, *is* reachable. The only
   error `sonar.NewClient` can return here comes from `SetBaseURL`, which
   appends `/` to the URL and calls `url.Parse` (sonarqube-client-go v2.7.1,
   `sonar/client.go:491-514`). `baseUrl` has no format validation in the CRD,
   and `buildConfigFromSpec` copies it unchecked.

   **Counterexample:** a ProviderConfig with `baseUrl: "http://[::1"` (or
   `"%zz"`) and a valid token resolves without error, then `NewClient` panics
   with `failed to parse URL: … missing ']' in host`. crossplane-runtime sets
   `RecoverPanic`, so the provider does not crash. But every reconcile of
   every resource using that ProviderConfig fails in `Connect` with a
   recovered panic and a stack trace, and no condition on the resource says
   why.

   **Fix:** `buildConfigFromSpec` parses `baseUrl` the way `SetBaseURL` does,
   and returns an error if it fails. *Proof of the fix:* `buildConfigFromSpec`
   now returns a config only if `url.Parse(withSlash(baseUrl))` succeeded,
   which is exactly `SetBaseURL`'s check on the same string. The retry option
   and `setDefaults` return no error with a non-nil base URL and HTTP client
   (`client.go:240-326`), so `sonar.NewClient` returns no error and
   `newClient` does not panic. Together with the auth-type argument above,
   (1) holds. ∎

2. For a `ProviderConfig`, `UseProviderConfig` passes
   `secretNamespace = &providerConfig.Namespace`. The `ProviderConfig` was
   fetched in `m`'s namespace, so it is `N`. Every read goes through
   `readSecret`, which, with a non-nil namespace, calls
   `GetTokenValueFromSecretInNamespace`. That function returns an error
   before any read when `selector.Namespace ≠ N`. ∎

## Check

`proof_test.go` resolves 3,000 random specs, with credentials present or
absent, valid or invalid sources, selectors to existing or missing secrets
and keys in or out of the tenant namespace, and valid or invalid base URLs.
Each spec is resolved both as a `ProviderConfig` and a
`ClusterProviderConfig`, against a fake cluster that records the namespace of
every Secret read. It checks (1) on every accepted config and (2) on every
read. The random specs rarely yield a valid basic-auth config, so
`TestBasicAuthNamespaces` enumerates all username/password namespace
combinations. Before the fix, `TestCounterexample` and `TestProof` failed on (1). All
pass now.
