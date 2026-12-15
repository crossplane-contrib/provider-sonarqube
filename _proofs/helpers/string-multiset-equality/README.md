# AreStringSlicesEqual is multiset equality

**Status:** PROVED
**Code:** `internal/helpers/formats.go:104` (`AreStringSlicesEqual`)

## Statement

For all `a, b []string`: `AreStringSlicesEqual(a, b)` is true if and only if
every string occurs the same number of times in `a` and in `b`.

## Proof

Write `#x(s)` for the number of occurrences of `x` in `s`. The function
returns false early when `len(a) != len(b)`; multisets with different sizes
differ, so this answer is right. Otherwise `n = len(a) = len(b)`.

After the first loop, `counts[x] = #x(a)`. The second loop decrements
`counts[x]` once per occurrence of `x` in `b` and returns false as soon as a
counter goes negative.

- (⇐) If `#x(a) = #x(b)` for all `x`, the counter of `x` reaches
  `#x(a) - #x(b) = 0` at the end and is never negative on the way, since it
  only decreases from `#x(a)`. The function returns true.
- (⇒) If the function returns true, every counter ends with
  `c_x = #x(a) - #x(b) ≥ 0`. Summing over all `x`:
  `Σ c_x = Σ #x(a) - Σ #x(b) = n - n = 0`. A sum of non-negative integers is
  zero only if every term is zero, so `#x(a) = #x(b)` for all `x`. ∎

## Check

`proof_test.go` compares the function with a sort-based reference on random
inputs over a three-letter alphabet, where collisions are frequent.
