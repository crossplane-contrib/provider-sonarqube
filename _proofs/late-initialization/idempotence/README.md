# Late initialization is idempotent

**Status:** PROVED
**Code:** every `LateInitialize*` listed in `../cases/README.md`

## Statement

For every kind, spec `s` and observation `o`:
`LateInitialize(LateInitialize(s, o), o) = LateInitialize(s, o)`.

So once a late-initialized spec is persisted, the next Observe against an
unchanged SonarQube reports `ResourceLateInitialized = false` and writes
nothing.

## Proof

- **F:** after the first pass, either `s.f` was set and stays unchanged, or
  `c(o)` held and `s.f` now holds a copy of `o.g`. If `o.g` was an empty
  slice, F's own guard (`len > 0`), or the `NormalizeEmpty` exception
  discussed in `../detection-completeness`, applies. In all other cases `s.f`
  is set, so the second pass skips it. If `c(o)` failed, it fails again,
  since `o` is unchanged.
- **K / R:** after the first pass, every element that matched an observed
  element holds an ID present in `o`. The second pass skips it: K skips set
  IDs, and R skips IDs present in `o`. Elements that did not match still do
  not match, since the matched fields are not written.
- Rules write disjoint fields, so the passes compose. ∎

## Check

`proof_test.go` applies `LateInitialize` twice on 20,000 random pairs per
kind and compares the two results.
