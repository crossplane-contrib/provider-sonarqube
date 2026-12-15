# Paginated reads terminate for any page size a server reports

**Status:** PROVED. Refuted before [#184](https://github.com/crossplane-contrib/provider-sonarqube/pull/184), which fixed it.
**Code:** `internal/clients/common/pagination.go:111` (`walkPages`), used by
`FetchAllPages` and `FindInPages`

## Statement

`walkPages` is written to protect itself against a misbehaving server: "a
server echoing a wrong index cannot cause an endless loop", and a zero
`PageSize` is rejected.

Formally: if every response reports the same `Total = T` and `PageSize = s`,
then `walkPages` calls `fetch` exactly `max(1, ⌈T/s⌉)` times when `s ≥ 1`, and
once, returning an error, when `s ≤ 0`.

## Counterexample

The loop stops when `paging.Total <= page*paging.PageSize`, and only
`PageSize == 0` is rejected:

1. `PageSize = -1`, `Total = 1`: `page*PageSize = -page < 1` for every page,
   so the loop never stops.
2. `PageSize = MaxInt64/2`, `Total = MaxInt64`: three pages hold the dataset,
   but `3·PageSize` overflows to a negative number, and so do the later
   products. The loop never stops. `PageSize = MaxInt64/2 + 1` overflows
   already at page 2.

In both cases the provider requests page after page until the reconcile
context expires, once per poll of every resource that reads this list.

## Fix

Reject `PageSize <= 0` like `PageSize == 0`, and test for the last page with
`Total <= 0 || (Total-1)/PageSize < page`, which cannot overflow.

*Proof of the fix.* For `T ≥ 1` and `s ≥ 1`,
`(T-1)/s < p ⇔ (T-1)/s ≤ p-1 ⇔ T-1 < p·s ⇔ T ≤ p·s` over the integers, so on
inputs where the old test did not overflow, the new test makes the same
decision. Both sides are evaluated without overflow: `0 ≤ (T-1)/s ≤ T-1`.
For constant `T ≥ 1` and `s ≥ 1`, the first page `p` with `(T-1)/s < p` is
`p = (T-1)/s + 1 = ⌈T/s⌉`. `T ≤ 0` stops at page 1. A non-positive size
returns an error at its first occurrence. Even when `Total` and `PageSize`
vary between responses, every page `p ≥ max(1, T_p)` is the last one, since
`(T_p-1)/s_p ≤ T_p-1 < p`. ∎

## Check

`proof_test.go` runs `FetchAllPages` against a server reporting each
combination of `Total` and `PageSize` from small, boundary and overflowing
values, and counts the fetches against the `max(1, ⌈T/s⌉)` bound. A budget of
10,000 calls stands in for the reconcile timeout. It failed for the two counterexamples before the fix and passes now.
