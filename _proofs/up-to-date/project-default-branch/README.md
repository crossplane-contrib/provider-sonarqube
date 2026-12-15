# A Project without defaultBranch converges whatever its main branch is called

**Status:** PROVED. Refuted before [#188](https://github.com/crossplane-contrib/provider-sonarqube/pull/188), which fixed it.
**Code:** `internal/clients/instance/project.go:147` (`IsProjectUpToDate`),
`internal/controller/instance/project/update.go:157` (`updateDefaultBranch`)

## Statement

Two invariants every `Is*UpToDate`/`Update` pair is meant to satisfy, here for
Project:

1. *Unset means unmanaged:* `spec.forProvider.defaultBranch` is optional,
   without a default. When it is unset, the main branch is not managed, like
   `containsAiCode` ("If unset, the flag is not managed").
2. *Convergence:* whenever `IsProjectUpToDate(s, o)` is false, `Update(s)`
   sends a request that makes the failing conjunct true.

Formally, for (1): with `s = {key: k}` and any observation `o` of project `k`
without links or an ALM binding, `IsProjectUpToDate(s, o)` holds. Links and
the ALM binding are excluded because they are managed as full sets: unset
means "none", and Update deletes what SonarQube has.

## Counterexample

`IsProjectUpToDate` checks
`IsProjectMainBranchUpToDate(o.branches, ptr.Deref(s.defaultBranch, "main"))`.
An unset `defaultBranch` therefore requires the main branch to be called
`main`. `updateDefaultBranch` does nothing when `defaultBranch` is unset
(`IsComparablePtrEqualComparable(nil, …)` is true), and nothing else changes
the main branch:

```yaml
spec:
  forProvider:
    key: k          # defaultBranch unset
# SonarQube: main branch "master"
```

This happens for every project whose main branch is not `main`: a project
imported from a repository whose default branch is `master`, or an instance
with `sonar.projectCreation.mainBranchName` set to something else. Every
Observe reports drift, every Update does nothing about it, and the resource
calls Update at every poll without ever becoming up to date. This violates
both (1) and (2).

## Fix

Check the main branch only when `defaultBranch` is set:
`(s.defaultBranch == nil || IsProjectMainBranchUpToDate(o.branches, *s.defaultBranch))`.

*Proof of the fix.* (1): with `s = {key: k}`, every conjunct of
`IsProjectUpToDate` holds. The key matches. Each `IsComparable*` holds on a nil
pointer (`../../helpers/optional-field-comparison`). `AreProjectLinksUpToDate`
holds for no spec links and no observed links. Every branch conjunct holds for a nil branch spec
(`GenerateBranchNewCodePeriodParameters(nil) = nil`, and purge protection
`spec == nil ⇒ true`). The main branch conjunct is now skipped. The new code
period holds for a nil spec. Quality profiles hold for an empty map. ALM
binding holds for nil spec and nil binding. `containsAiCode` holds for nil.
(2), main branch conjunct: it can now be false only when `defaultBranch = b`
is set and the main branch is not `b`. Then `o.defaultBranch ≠ b`, since
Observe sets `o.defaultBranch` to the main branch, so `updateDefaultBranch`
sends `SetMain(b)`. ∎

## Check

`proof_test.go` checks the counterexample, and (1) on 20,000 random
observations. Both failed before the fix and pass now.
