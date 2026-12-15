# Applying a permission delta makes the observed set equal to the desired set

**Status:** PROVED
**Code:**
- `internal/controller/iam/group/group.go:341` (`computePermissionsDelta`)
- `internal/controller/iam/permissionstemplate/update.go:350`
- every other caller that computes `add = StringSetDifference(desired, observed)`
  and `remove = StringSetDifference(observed, desired)`

## Statement

For all `desired, observed []string`, with
`add = StringSetDifference(desired, observed)` and
`remove = StringSetDifference(observed, desired)`:

1. `(set(observed) ∪ set(add)) \ set(remove) = set(desired)`, so after the
   writes succeed the next Observe finds the resource up to date
   (`AreStringSlicesEqualDeDuped`, see `../string-set-equality`);
2. `set(add) ∩ set(remove) = ∅`, so the order of the add and remove requests,
   which run concurrently, does not matter;
3. `add` and `remove` are both empty if and only if
   `set(desired) = set(observed)`, so an up-to-date resource sends no request.

## Proof

Let `D = set(desired)` and `O = set(observed)`. By
`../string-set-difference`, `set(add) = D \ O` and `set(remove) = O \ D`.

1. `(O ∪ (D \ O)) \ (O \ D) = (O ∪ D) \ (O \ D) = D`: an element of `O ∪ D`
   is removed exactly when it is in `O` and not in `D`, so what remains is
   `D`.
2. `(D \ O) ∩ (O \ D) = ∅`, since an element of the first set is not in `O`
   and every element of the second set is.
3. `D \ O = ∅ ∧ O \ D = ∅ ⇔ D ⊆ O ∧ O ⊆ D ⇔ D = O`. ∎

## Check

`proof_test.go` applies the delta to a set model and checks all three
properties on random inputs.
