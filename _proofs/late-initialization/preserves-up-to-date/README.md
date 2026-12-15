# Late initialization never makes an up-to-date resource outdated

**Status:** PROVED
**Code:** every `LateInitialize*` and `Is*UpToDate` pair wired in `../cases/cases.go`

## Statement

For every kind whose up-to-date check depends only on `(s, o)`:
`UpToDate(s, o) ⇒ UpToDate(LateInitialize(s, o), o)`.

So late initialization alone never triggers an `Update` call.

## Proof

Write `UpToDate = ∧_f check_f(s.f, o)`. For an F rule on `f`, `check_f` has the
form `s.f unset ∨ eq(s.f, o.g)`, and the table in `../cases/README.md` lists, for
each kind, the same `g` that `check_f` compares against, possibly up to set
equality. After F, `s.f = copy(o.g)`, so `eq(s.f, o.g)` holds. Fields that F
does not change keep their conjunct.

QualityGate (R) and QualityProfile need the association step.
`UpToDate(s, o)` requires every association to be up to date. A spec
condition without an ID, or with a stale ID, forms its own association with
`UpToDate = false`. So if `UpToDate(s, o)` holds, every condition already
carries a valid ID, R changes nothing, and only F on `default` (compared with
`o.isDefault`) remains. QualityProfile associations match on the rule key,
which late initialization never writes, so they are unchanged, and F on
severity, prioritized and impacts fills the values the association compares. ∎

## Check

`proof_test.go` checks the implication on 20,000 random pairs per kind. It
skips the kinds whose check also compares credentials or saved secrets
(EmailConfiguration, License, the ALM kinds, GitHub/GitLabConfiguration,
Webhook): none of their late-initialized fields enter those comparisons.
