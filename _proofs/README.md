# Proofs

Invariants the provider relies on without stating them in types or tests,
each with a statement, a proof or a counterexample, and an executable check.

## Layout

```
_proofs/
├── <area>/                  one directory per part of the code
│   └── <invariant>/         one directory, and one Go package, per invariant
│       ├── README.md        statement, proof or counterexample, fix
│       └── proof_test.go    the executable check
├── late-initialization/cases/   resource table shared by the late-initialization proofs
└── internal/proofkit/       random generators and helpers shared by the checks
```

To add an invariant, create `<area>/<invariant>/` with both files.

## Running

```sh
_proofs/run.sh                          # every check
_proofs/run.sh _proofs/cache            # one area
go test ./_proofs/cache/store-generation  # one check
```

`./...` patterns skip directories starting with `_`, so `make test` and the
linters ignore `_proofs`, and `run.sh` lists the packages explicitly. A check
of a REFUTED invariant fails on the code that has the defect and passes once
the fix is in.

## What counts as a proof

The README holds the proof: an argument over the code, citing file and line,
and naming any assumption about SonarQube or a dependency. The check is
evidence, not the proof. It runs the real code on random inputs
(`proofkit.ForAll`, 20,000 cases from small domains where collisions are
frequent), on exhaustive enumerations, on forced interleavings, or on the
source itself (`go/ast`). It reaches unexported functions through
`go:linkname` where needed.
