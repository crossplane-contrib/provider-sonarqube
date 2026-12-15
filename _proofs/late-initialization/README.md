# Late initialization

Invariants of the `LateInitialize*` functions, and of the
`ResourceLateInitialized` and `ResourceUpToDate` values that each controller's
`Observe` derives from them. The rule schema the proofs argue over, and the
rules of each kind, are in [cases/README.md](cases/README.md).

| invariant | status |
|---|---|
| [fills-only-unset](fills-only-unset/) | PROVED |
| [idempotence](idempotence/) | PROVED |
| [preserves-up-to-date](preserves-up-to-date/) | PROVED |
| [detection-completeness](detection-completeness/) | REFUTED for User and QualityProfile |
| [observation-untouched](observation-untouched/) | REFUTED for Group and PermissionsTemplate |
