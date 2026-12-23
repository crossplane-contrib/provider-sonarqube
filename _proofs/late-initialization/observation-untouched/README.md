# Late initialization neither changes the observation nor aliases it

**Status:** PROVED. Group and PermissionsTemplate were refuted before
[#187](https://github.com/crossplane-contrib/provider-sonarqube/pull/187),
which fixed them.
**Code:** `internal/clients/iam/group.go:61` (`LateInitializeGroup`),
`internal/clients/iam/permissions_template.go:68` (`LateInitializePermissionsTemplate`)

## Statement

For every kind, after `LateInitialize(s, o)`:

1. `o` is unchanged;
2. no slice or map reachable from `s` shares its backing array with one
   reachable from `o`.

(2) matters because the two live in the same object: `spec.forProvider` and
`status.atProvider`. A later in-place write to one would show up in the
other.

## Proof (18 kinds)

No rule writes to `o`. Every F rule on a slice or map copies it
(`slices.Clone`, `append([]T(nil), …)`, `copy`, or building a new map). The
F rules on scalars copy the value into a new pointer (`AssignIfNil` takes `val`
by value).

## Counterexample

`AssignIfNil(&spec.Permissions, observation.Permissions)` takes the slice
header by value and stores a pointer to that copy. The header still points to
the observation's backing array:

```
group.spec.forProvider.permissions  ─┐
                                     ├─> same array
group.status.atProvider.permissions ─┘
```

`PermissionsTemplate.creatorPermissions` works the same way.

This has a concrete effect. When `Observe` reports late initialization,
crossplane-runtime calls `client.Update(ctx, managed)` and decodes the API
server's reply into the same object. The decoder reuses a slice's backing
array when its capacity allows, and decodes `status` after `spec`. The
`status` in the reply is the one stored by the *previous* reconcile. So the
in-memory `spec.forProvider.permissions` becomes the previous observation,
while the spec just persisted holds the current one. If the Group is also
outdated for another reason, for example its description, crossplane-runtime
then calls the external `Update` with that in-memory object, and
`computePermissionsDelta` resets the group's permissions in SonarQube to the
previous observation:

```
observation now      = [admin, scan]       -> late-initialized and persisted spec
stored status        = [gateadmin, profileadmin]
in-memory spec after the reply is decoded  = [gateadmin, profileadmin]
external Update      : add gateadmin, profileadmin; remove admin, scan
```

The next reconcile reverts it, since the persisted spec is right, so the
permissions flap once. `decode_test.go` reproduces the decode step with the
apimachinery deserializer.

## Fix

Clone the slices (`slices.Clone`), as `LateInitializeUser` and
`LateInitializeGitLabConfiguration` already do.

*Proof of the fix:* `slices.Clone` of a non-empty slice allocates a new
backing array, which completes the F-rule argument for these two fields. A
nil slice stays nil, and an empty slice gets no backing array to share.

## Check

`proof_test.go` checks (1) with a deep copy and (2) by walking both values
for backing-array pointers (`proofkit.SharedMemory`), on 20,000 random pairs
per kind. Before the fix, `TestProof/Group`, `TestProof/PermissionsTemplate` and
`TestDecodeThroughAlias` failed. All three pass now.
