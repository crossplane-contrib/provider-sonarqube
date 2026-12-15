# The spec external name initializer never overwrites an external name

**Status:** PROVED (by inspection; no executable check)
**Code:** `internal/helpers/reconciler.go:188` (`newSpecExternalNameInitializer`)

## Statement

For every managed resource `m`:

1. if `m` has an external name, the initializer changes nothing and makes no
   API call;
2. otherwise it sets the external name to `externalName(m)` and persists it
   with exactly one `Update`;
3. applying the initializer twice in a row has the same effect as applying it
   once (idempotence).

## Proof

The first statement of the function returns `nil` when
`meta.GetExternalName(m) != ""`, before any write (1). Otherwise, if the type
assertion fails, it returns an error without writing. If it succeeds, it calls
`meta.SetExternalName` and then a single `kube.Update` (2). After (2) the
external name is set, unless `externalName(m)` returned `""`, so a second
application falls into case (1) (3).

`externalName` returns `""` only if the spec field it reads is empty. All
eleven callers read a required field with `MinLength=1`: DevOpsPermissionMapping
`role`, Project, Plugin, Portfolio, Application and the five ALM kinds `key`,
QualityGate `name`. So the external name is always set after (2).

## Check

None: `managed.Reconciler` hides its initializers, and the function is
generic, so `go:linkname` cannot reach it. The repository's own tests cover
it in `internal/helpers/reconciler_test.go`.
