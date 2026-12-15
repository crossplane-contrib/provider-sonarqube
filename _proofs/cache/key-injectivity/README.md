# Cache keys are unambiguous and query parameters are canonical

**Status:** PROVED
**Code:** `internal/clients/common/cache/key.go:41` (`Key.String`),
`key.go:73` (`EncodeParams`)

## Statement

1. `EncodeParams` is canonical and injective: for all `m1, m2 map[string]string`,
   `EncodeParams(m1) = EncodeParams(m2) ⇔ m1 = m2`, whatever the map
   iteration order.
2. `Key.String` is injective on the keys the provider builds: for keys
   `k1, k2` whose `Scope` comes from `ScopeFromConfig` (or is any string
   without NUL), whose `Namespace` is one of the `*CacheNamespace` constants,
   and whose `Params` comes from `EncodeParams`:
   `k1.String() = k2.String() ⇒ k1 = k2`.

(2) is what keeps two singleflight calls on different datasets from being
coalesced (`fetch.go:41`).

## Proof

1. `url.Values.Encode` writes `QueryEscape(k)=QueryEscape(v)` pairs joined by
   `&`, sorted by key. `QueryEscape` escapes `&`, `=` and `%`, so the output
   splits uniquely back into escaped pairs, and `QueryUnescape ∘ QueryEscape = id`.
   So `url.ParseQuery(EncodeParams(m))` gives back `m`, which makes
   `EncodeParams` injective. Sorting makes the output independent of
   iteration order.
2. `k.String() = Scope + "\x00" + Namespace + "\x00" + Params`. If no component
   contains `\x00`, splitting the string at its two NUL bytes recovers the
   three components, so the map `k ↦ k.String()` has a left inverse and is
   injective. No component contains NUL: `ScopeFromConfig` returns lowercase
   hex, `QueryEscape` encodes NUL as `%00`, and the check below verifies the
   namespace constants.

## Check

`proof_test.go` checks the round trip of (1) on random maps whose strings
contain the separators `&`, `=`, `%` and NUL. For (2) it reads every
`*CacheNamespace` constant from the source with `go/ast` and checks that none
contains NUL.
