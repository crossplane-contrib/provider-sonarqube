# Proofs

Invariants the provider relies on without stating them in types or tests,
each with a statement, a proof or a counterexample, and an executable check.

## Layout

```
_proofs/
├── <area>/                  one directory per part of the code
│   ├── README.md            the area's invariants and their status
│   └── <invariant>/         one directory, and one Go package, per invariant
│       ├── README.md        statement, proof or counterexample, fix
│       └── proof_test.go    the executable check
├── late-initialization/cases/   resource table shared by the late-initialization proofs
└── internal/proofkit/       random generators and helpers shared by the checks
```

To add an invariant, create `<area>/<invariant>/` with both files and add a
row to the area's README and to the table below.

## Running

```sh
_proofs/run.sh                          # every check
_proofs/run.sh _proofs/cache            # one area
go test ./_proofs/cache/store-generation  # one check
```

`./...` patterns skip directories starting with `_`, so `make test` and the
linters ignore `_proofs`, and `run.sh` lists the packages explicitly. A check
of an invariant that was refuted passes now that its fix is merged. The
"fix PR" column links the fix, and each invariant's README keeps the
counterexample it removed.

## What counts as a proof

The README holds the proof: an argument over the code, citing file and line,
and naming any assumption about SonarQube or a dependency. The check is
evidence, not the proof. It runs the real code on random inputs
(`proofkit.ForAll`, 20,000 cases from small domains where collisions are
frequent), on exhaustive enumerations, on forced interleavings, or on the
source itself (`go/ast`). It reaches unexported functions through
`go:linkname` where needed.

## Index

| area | invariant | status | fix PR |
|---|---|---|---|
| helpers | [string-multiset-equality](helpers/string-multiset-equality/) | PROVED |  |
| helpers | [string-set-equality](helpers/string-set-equality/) | PROVED |  |
| helpers | [string-set-difference](helpers/string-set-difference/) | PROVED |  |
| helpers | [set-delta-convergence](helpers/set-delta-convergence/) | PROVED |  |
| helpers | [optional-field-comparison](helpers/optional-field-comparison/) | PROVED |  |
| reconciler | [poll-jitter-bounds](reconciler/poll-jitter-bounds/) | PROVED |  |
| reconciler | [spec-external-name-initializer](reconciler/spec-external-name-initializer/) | PROVED (inspection) |  |
| cache | [key-injectivity](cache/key-injectivity/) | PROVED |  |
| cache | [scope-injectivity](cache/scope-injectivity/) | PROVED (fixed) | [#182](https://github.com/crossplane-contrib/provider-sonarqube/pull/182) |
| cache | [store-generation](cache/store-generation/) | PROVED |  |
| cache | [fetch-freshness](cache/fetch-freshness/) | PROVED |  |
| cache | [write-invalidation](cache/write-invalidation/) | PROVED (assumptions A1 and A2) |  |
| cache | [ttl-below-creation-grace-period](cache/ttl-below-creation-grace-period/) | PROVED (fixed) | [#183](https://github.com/crossplane-contrib/provider-sonarqube/pull/183) |
| pagination | [walk-pages-termination](pagination/walk-pages-termination/) | PROVED (fixed) | [#184](https://github.com/crossplane-contrib/provider-sonarqube/pull/184) |
| pagination | [fetch-all-pages-completeness](pagination/fetch-all-pages-completeness/) | PROVED |  |
| pagination | [quality-profile-rules-termination](pagination/quality-profile-rules-termination/) | PROVED (SDK contract) |  |
| late-initialization | [fills-only-unset](late-initialization/fills-only-unset/) | PROVED |  |
| late-initialization | [idempotence](late-initialization/idempotence/) | PROVED |  |
| late-initialization | [preserves-up-to-date](late-initialization/preserves-up-to-date/) | PROVED |  |
| late-initialization | [detection-completeness](late-initialization/detection-completeness/) | PROVED (fixed for User, QualityProfile) | [#185](https://github.com/crossplane-contrib/provider-sonarqube/pull/185), [#186](https://github.com/crossplane-contrib/provider-sonarqube/pull/186) |
| late-initialization | [observation-untouched](late-initialization/observation-untouched/) | PROVED (fixed for Group, PermissionsTemplate) | [#187](https://github.com/crossplane-contrib/provider-sonarqube/pull/187) |
| up-to-date | [project-default-branch](up-to-date/project-default-branch/) | PROVED (fixed) | [#188](https://github.com/crossplane-contrib/provider-sonarqube/pull/188) |
| client-config | [provider-config-resolution](client-config/provider-config-resolution/) | PROVED ((1) fixed) | [#189](https://github.com/crossplane-contrib/provider-sonarqube/pull/189) |

## Candidates not yet formalized

- QualityProfile `rules` and QualityGate `conditions` have no uniqueness
  constraint on the rule key or metric. Associations are keyed by them, so a
  duplicate entry silently shadows the previous one. Deciding whether to
  reject duplicates (CRD validation) or merge them is a design choice.
- Pagination against a server that keeps raising `Total` is bounded only by
  the reconcile timeout. No client-side page cap exists, by design.
