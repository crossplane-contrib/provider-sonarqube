# Observe reports every change late initialization makes

**Status:** PROVED. User and QualityProfile were refuted before
[#185](https://github.com/crossplane-contrib/provider-sonarqube/pull/185) and
[#186](https://github.com/crossplane-contrib/provider-sonarqube/pull/186),
which fixed them.
**Code:** the `ResourceLateInitialized` expression of each controller's `Observe`

## Statement

crossplane-runtime persists the spec after Observe only if Observe returns
`ResourceLateInitialized = true`. The intended invariant: for every kind,
spec `s` and observation `o`, with `s' = LateInitialize(s, o)`:

`s' ≠ s (ignoring fields set to an empty value) ⇒ Detect(s, s')`

Fields filled with an empty value are excluded on purpose: Group and
PermissionsTemplate leave them out of `Detect` (`IsGroupLateInitialized`,
`IsPermissionsTemplateLateInitialized`), since persisting `""` or `[]` adds
nothing.

## Proof (18 kinds)

Kinds whose `Detect` is `!cmp.Equal(before, after)` (Dashboard, License,
Plugin, Portfolio, RemediationAgentSchedule, Rule, UserToken) satisfy the
invariant by construction. Kinds whose LateInitialize does nothing satisfy it
trivially. The rest compare field by field, and each F/K/R field of the table
in `../cases/README.md` appears in their `Detect`, compared with pointer equality
or nil-ness. JiraOrganizationBinding returns whether it changed the spec.

## Counterexample 1: User

`LateInitializeUser` fills `scmAccounts` when the spec has none and SonarQube
has some. `IsUserLateInitialized` compares `scmAccounts` with
`AreUserScmAccountsUpToDate(former, current)`, which returns true whenever
`former` is nil, since an unset spec field is "not managed". So filling it is
never detected:

```
spec        = {login: a, email: e, local: true}      # scmAccounts unset
observation = {email: e, local: true, scmAccounts: [x]}
LateInitialize → spec.scmAccounts = [x], IsUserLateInitialized = false
```

The filled value is never persisted, unless another field is filled in the
same pass.

*Fix:* compare `scmAccounts` by nil-ness and set equality, with a helper that
treats nil as distinct from non-nil.

## Counterexample 2: QualityProfile

`LateInitializeQualityProfileRules` fills `rules[].impacts` when unset.
`WereQualityProfileRulesLateInitialized` compares only `severity` and
`prioritized`:

```
spec.rules  = [{rule: r, severity: MAJOR, prioritized: false}]   # impacts unset
observation = rule r active, severity MAJOR, impacts [{MAINTAINABILITY, HIGH}]
LateInitialize → rules[0].impacts = {MAINTAINABILITY: HIGH}, ResourceLateInitialized = false
```

*Fix:* also compare `impacts` in `WereQualityProfileRulesLateInitialized`.

*Proof of both fixes:* each fix adds the missing F field to `Detect`, compared
so that `nil → non-nil` counts as a change, which completes the field-by-field
argument above for these two kinds.

## Check

`proof_test.go` runs every kind on 20,000 random pairs, and compares
`NormalizeEmpty(before)` with `NormalizeEmpty(after)` against `Detect`. Before
the fixes, `TestProof/User` and `TestProof/QualityProfile` failed with the
counterexamples. Both pass now.
