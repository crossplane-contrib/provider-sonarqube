# Distinct connections get distinct cache scopes

**Status:** PROVED. Refuted before [#182](https://github.com/crossplane-contrib/provider-sonarqube/pull/182), which fixed it.
**Code:** `internal/clients/common/cache/key.go:53` (`ScopeFromConfig`)

## Statement

The documented contract: "Two configs that differ in any of those fields
[base URL, auth type, token, username, password] get different scopes", so
that "two credentials never share cached data" (`cache/doc.go`).

Formally, for configs `c1, c2`, if `fields(c1) ≠ fields(c2)` then
`ScopeFromConfig(c1) ≠ ScopeFromConfig(c2)`, up to SHA-256 collisions.

## Counterexample

`ScopeFromConfig` hashes `strings.Join(fields, "\x00")`. Joining with a
separator is not injective when the fields themselves may contain it, and
credentials are arbitrary bytes read from a Kubernetes Secret:

| config | BaseURL | AuthType  | Token | Username | Password  |
|--------|---------|-----------|-------|----------|-----------|
| c1     | `u`     | BasicAuth | ``    | `a\x00b` | `c`       |
| c2     | `u`     | BasicAuth | ``    | `a`      | `b\x00c`  |

Both join to `u\x00BasicAuth\x00\x00a\x00b\x00c`, so both get the same scope.
A ProviderConfig with c1 is then served the responses cached for c2, without
SonarQube ever checking c1's credentials.

Impact is low: building a colliding pair requires knowing the other
credentials. But the property the scope exists for, isolating credentials,
does not hold.

## Fix

The fix hashes each field with its length as a prefix, which makes the
encoding injective. The decoder reads a length `n`, then `n` bytes, and
repeats, so the field sequence is recovered without ambiguity. SHA-256 is then
applied to distinct strings. Scopes only live in process memory, so changing
them needs no migration.

## Check

`proof_test.go` checks the counterexample above, then compares the scopes of
random config pairs with field values drawn from `{"", "a", "b", "\x00",
"a\x00b"}`. It failed with the counterexample before the fix and passes now.
