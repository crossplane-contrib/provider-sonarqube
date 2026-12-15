# Unset optional fields never cause drift

**Status:** PROVED
**Code:** `internal/helpers/formats.go:46-101`
(`IsComparablePtrEqualComparable`, `IsComparableSlicePtrEqualComparableSlice`,
`IsComparableMapPtrEqualComparableMap`, `IsComparablePtrEqualComparablePtr`)

## Statement

For every comparable `T`, `ptr *T`, `val T`, `p, q *T`:

1. `IsComparablePtrEqualComparable(nil, val)`; and for `ptr ≠ nil`, the result
   is `*ptr == val`. The slice and map variants behave the same, except that a
   nil and an empty collection compare equal.
2. `IsComparablePtrEqualComparablePtr` is an equivalence relation on `*T`
   (reflexive, symmetric, transitive), where two nil pointers are equal and a
   nil pointer differs from any non-nil one.

Property 1 is what makes an unset optional spec field mean "not managed" in
every `Is*UpToDate` function.

## Proof

1. Each function returns true when the pointer is nil, and otherwise returns
   `cmp.Equal(*ptr, val)`. For a comparable `T` without an `Equal` method,
   `cmp.Equal` is `==`. With `cmpopts.EquateEmpty`, a nil collection equals
   an empty one.
2. The relation is `p = q = nil ∨ (p ≠ nil ∧ q ≠ nil ∧ *p == *q)`. It is the
   union of two disjoint equivalence relations: one on `{nil}` and one, `==`,
   on non-nil pointers. Such a union is an equivalence relation. ∎

## Check

`proof_test.go` checks both properties on random strings, string slices and
string maps.
