# Poll jitter stays positive, bounded and above the minimum

**Status:** PROVED
**Code:** `internal/helpers/reconciler.go:159` (`pollJitterHook`), validated by
`ValidatePollJitterPercentage` (`reconciler.go:96`) and `ValidateMinPollInterval`.

## Statement

For every `percentage ∈ [1, 50]`, `minimum ≥ 0` and `p > 0` (a poll interval as
passed by crossplane-runtime's `effectivePollInterval`), the hook returns `r`
with:

1. `r > 0`, so the resource keeps being polled;
2. `p ≥ minimum ⇒ r ≥ minimum`, so jitter never undercuts `--min-poll-interval`;
3. `|r - p| ≤ spread`, where `spread = ⌊p · percentage / 100⌋` as computed in
   float64;
4. the hook never panics: `rand.N` gets a positive argument and no int64
   arithmetic overflows.

## Proof

Let `f = percentage / 100 ∈ (0, 0.5]`. In float64, `p·f ≤ 2^63 · 0.5 = 2^62`,
which fits in an int64, so `spread = Duration(float64(p) · f)` is well defined
and `0 ≤ spread ≤ p/2 + ε`, where the rounding error `ε < 1` for `p < 2^53` and
`ε ≤ p · 2^-52` otherwise. In both cases `spread < p`.

If `spread ≤ 0` the hook returns `p > 0`, and all four claims hold. Otherwise:

- `lowest = max(p - spread, min(p, minimum))`. Both terms are at most `p`, and
  `p - spread ≥ 1`, so `1 ≤ lowest ≤ p`.
- `highest = p + min(spread, MaxInt64 - p)`. The added term is at most
  `MaxInt64 - p`, so `p ≤ highest ≤ MaxInt64` without overflow.
- `highest - lowest + 1 ≤ MaxInt64 - 1 + 1`, which does not overflow, and is
  `≥ p - p + 1 = 1`, so `rand.N` gets a positive argument (4).
- `r = lowest + rand.N(highest - lowest + 1) ∈ [lowest, highest]`.

So `r ≥ lowest ≥ 1` (1). If `p ≥ minimum`, then `lowest ≥ min(p, minimum) = minimum`
(2). And `p - spread ≤ lowest ≤ r ≤ highest ≤ p + spread` (3). ∎

crossplane-runtime clamps intervals set by annotation to the minimum before
calling the hook (`effectivePollInterval`, crossplane-runtime
`pkg/reconciler/managed/reconciler.go:946`). The precondition `p ≥ minimum`
can only fail for the global `--poll` value, and then (1), (3) and (4) still
hold.

## Check

`proof_test.go` calls the unexported hook through `go:linkname` on 200,000
random and edge values, including `MaxInt64`.
