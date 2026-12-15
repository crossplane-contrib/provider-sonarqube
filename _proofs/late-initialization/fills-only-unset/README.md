# Late initialization only fills unset fields

**Status:** PROVED
**Code:** every `LateInitialize*` listed in `../cases/README.md`

## Statement

For every kind, spec `s` and observation `o`, `LateInitialize(s, o)` changes
no field of `s` that was set, except QualityGate `conditions[].id` set to an
ID that no longer exists in SonarQube (rule R, designed to replace it).

## Proof

Rules F and K only write fields that were unset, under their guard. Rule R
also writes `id` when it is set but absent from `o`. That is the documented
exception, and only QualityGate uses it. No other statement of any
`LateInitialize*` writes to `s`, as the table in `../cases/README.md` shows. ∎

## Check

`proof_test.go` runs every kind's `LateInitialize` on 20,000 random
spec/observation pairs, and walks the spec before and after
(`proofkit.OverwrittenPaths`). It fails on any set field that changed, other
than the paths listed in `Resource.Overwrites`.
