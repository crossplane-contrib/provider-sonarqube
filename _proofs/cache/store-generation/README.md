# A value read before an invalidation is never stored after it

**Status:** PROVED
**Code:** `internal/clients/common/cache/store.go:119-169` (`ttlStore.Get`, `Set`,
`SetFor`, `Invalidate`)

## Statement

For every bucket `b = (scope, namespace)` and every history of `Get`, `Set` and
`Invalidate` calls, a `Set(k, v, g)` where `k ∈ b` and `g` was returned by a
`Get` of a key of `b` succeeds if and only if no `Invalidate` covering `b` took
effect between that `Get` and the `Set`.

## Proof

`Set` calls `SetFor` with the TTL of the store, so both are written `Set` below.
All three operations hold `s.mu`, `Get` in read mode and the others in write
mode, so they are linearizable and the history can be read as a sequence.

Let `gen(b)` be `s.generations[b]`, `0` if absent, and `clock` be `s.clock`.

- *Invariant I:* `gen(b) ≤ clock` for every `b`. It holds initially, since
  `0 ≤ 0`. `Invalidate` first increments `clock`, then sets `gen(b) = clock`
  for the buckets it covers. Other buckets keep `gen ≤ old clock < clock`.
  Nothing else writes these fields.
- *Monotonicity:* every `Invalidate` covering `b` sets `gen(b)` to a value
  greater than all previous values of `gen(b)`: by I, the old `gen(b) ≤ old clock < new clock = new gen(b)`.
  So `gen(b)` strictly increases with each invalidation of `b`, and does not
  change otherwise.

`Get` returns `g = gen(b)` at its linearization point. `Set` succeeds if and
only if `gen(b) = g` at its own point. By monotonicity, `gen(b)` is unchanged
between the two points if and only if no `Invalidate` covering `b` took place
between them. ∎

`Invalidate` also removes the entries of `b` under the same lock, so a value
stored before an invalidation is not served after it either.

## Check

`proof_test.go` runs random sequential histories over two scopes and two
namespaces against a reference model, and asserts that the result of every
`Set` matches the model. It also runs a concurrent test under `-race`:
writers continuously `Get` and `Set` the value they read, an invalidator bumps
a version counter and invalidates, and the test checks that no stored value
is older than the last completed invalidation.
