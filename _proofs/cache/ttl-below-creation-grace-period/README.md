# The observe cache TTL stays below the creation grace period

**Status:** PROVED. Refuted before [#183](https://github.com/crossplane-contrib/provider-sonarqube/pull/183), which fixed it.
**Code:** `cmd/provider/main.go:118-130`, `internal/clients/common/cache/default.go:26-62`,
contract rule 4 in `internal/clients/common/cache/doc.go`

## Statement

Contract rule 4 of the cache package: "The TTL must stay below
crossplane-runtime's creation grace period (30s, see MaxTTL), so that a
resource created by this provider is always observed from fresh data once the
grace period is over."

Formally: for every flag set the provider starts with, if the observe cache is
enabled, then `0 < --observe-cache-ttl < --creation-grace-period`.

## Counterexample

`--creation-grace-period` was made configurable after the cache was added.
`Options.Validate` still bounds the TTL by the constant `MaxTTL = 30s`, and
nothing compares it with the configured grace period:

```
provider --enable-observe-cache --observe-cache-ttl=20s --creation-grace-period=5s
```

starts. So does `--creation-grace-period=0s` with any TTL.

Why it matters: right after `Create`, crossplane-runtime requeues the resource
at once. An Observe that reads a SonarQube list which does not show the new
object yet caches that miss for up to one TTL. Inside the grace period the
reconciler ignores "does not exist". Once the period ends it trusts it. With
TTL ≥ grace period, the cached miss can outlive the grace period, and the
reconciler calls `Create` again (a second webhook, or a "key already exists"
error).

## Fix

`cache.Options` gains `CreationGracePeriod`. `Options.Validate` requires
`0 < TTL < CreationGracePeriod` when the cache is enabled, and `main` passes
`--creation-grace-period`. `MaxTTL` is removed: the bound is now the grace
period actually configured. With the fix:

- *Proof.* `main` calls `observecache.Configure(Options{Enabled: true, TTL: ttl, CreationGracePeriod: grace})`
  whenever the cache is enabled, before building any client, and exits if it
  returns an error. `Configure` returns `Validate`'s error, and `Validate`
  returns an error unless `0 < ttl < grace`. So every process with an enabled
  cache has `0 < ttl < grace`. ∎

`FetchVersion` entries may outlive the grace period. They cannot hide a created
object: the only ones, the rules of a Quality Profile, are read after
SonarQube returned the profile itself, which is never cached.

## Check

`proof_test.go` builds the provider binary and runs it with no reachable
cluster, so it stops right after flag validation. It asserts that every
`(ttl, grace)` pair with `ttl ≥ grace` is rejected and every pair with
`ttl < grace` is accepted. It failed with the counterexamples above before the fix and passes now.
