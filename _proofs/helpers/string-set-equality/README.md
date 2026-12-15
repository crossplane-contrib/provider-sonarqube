# AreStringSlicesEqualDeDuped is set equality

**Status:** PROVED
**Code:** `internal/helpers/formats.go:129` (`AreStringSlicesEqualDeDuped`)

## Statement

For all `a, b []string`: `AreStringSlicesEqualDeDuped(a, b)` is true if and
only if `set(a) = set(b)`.

Every `Is*UpToDate` function that compares unordered lists (permissions,
projects, SCM accounts, tags) relies on it.

## Proof

If both slices are empty, both sets are empty and the function returns true.
Otherwise it builds `A = set(a)` and `B = set(b)` as Go maps. It returns false
if `|A| ≠ |B|`, which is right because sets of different sizes differ. Then it
returns true if and only if `A ⊆ B`. For finite sets, `|A| = |B| ∧ A ⊆ B ⇒ A = B`,
and `A = B ⇒ A ⊆ B`. ∎

## Check

`proof_test.go` compares the function with a reference set comparison on
random inputs.
