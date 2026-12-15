# StringSetDifference returns the sorted set difference

**Status:** PROVED
**Code:** `internal/helpers/formats.go:252` (`StringSetDifference`)

## Statement

For all `from, exclude []string`, `d = StringSetDifference(from, exclude)`
satisfies:

1. `set(d) = set(from) \ set(exclude)`;
2. `d` has no duplicates;
3. `d` is sorted in ascending order.

## Proof

The loop visits every `v` in `from`. It skips `v` if `v ∈ set(exclude)` or if
`v` was already appended (`seen`), and appends it otherwise, recording it in
`seen`.

1. Each appended `v` is in `from` and not in `exclude`, so
   `set(d) ⊆ set(from) \ set(exclude)`. Each `v ∈ set(from) \ set(exclude)` is
   appended at its first occurrence in `from`, because `seen` does not yet
   hold it, so the inclusion also holds the other way.
2. A value is appended only when it is not in `seen`, and is added to `seen`
   right away, so it is appended at most once.
3. `slices.Sort` sorts the result, and sorting does not change the elements. ∎

## Check

`proof_test.go` checks the three properties on random inputs.
