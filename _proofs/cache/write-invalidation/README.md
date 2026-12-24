# Every write through a cached client invalidates what it can change

**Status:** PROVED, under assumptions A1 and A2
**Code:** the `cached*Client` decorators in `internal/clients/{iam,instance,integration}/*cache*.go`
and `internal/clients/instance/plugin.go`; contract rules 2 and 3 in
`internal/clients/common/cache/doc.go`

## Statement

For every SonarQube write the provider can send through a client whose reads
are cached, after the write returns, with or without an error, no entry of the
same scope that the write may have changed is served from the store.

## Proof

*Structure.* Every client constructor that has a cached counterpart returns
the decorated client (`New*Client` → `NewCached*Client(…, cache.ForConfig(config))`).
The one raw client of a cached service is the `Projects` client of
InstanceConfiguration (`internal/clients/instance/instance_configuration.go:89`).
Its interface, `DefaultProjectVisibilityClient`, only exposes
`UpdateDefaultVisibility`, which changes the visibility of future projects,
and no cached dataset holds that. The check
verifies, from the source, that for every decorator and every method of the
decorated interface, embedded interfaces included (148 methods), exactly one
of these holds:

1. the method is overridden and reads through `cache.Fetch`/`FetchWithResponse`;
2. the method is overridden and its *first statement* is a `defer` of an
   invalidation (`Invalidate`, `InvalidateEntities`, or a decorator helper
   calling one). `defer` runs on every return path, including errors and
   panics, so the invalidation follows the write whatever its outcome
   (rule 2);
3. the method passes through, and is listed in `passThrough` with a reason.

*Coverage of each overridden write.* By inspection of the invalidated
namespaces (see the decorator files):

| write | invalidates | dataset changed by the write |
|---|---|---|
| Permissions Add/RemoveGroup | `permissions/groups` | group permissions of a project or global |
| Permissions Add/RemoveUser | `permissions/users` | user permissions |
| Template group/user/creator writes, Create/Update/Delete/SetDefault | the template namespaces it touches, plus `permissions/search_templates` | template lists and members |
| QG/QP Add/Remove Group/User | `*/search_groups`, `*/search_users` | editors of that gate or profile |
| UserTokens Generate/Revoke | `user_tokens/search` | tokens of a user |
| Webhooks Create/Update/Delete | `webhooks/list` | webhooks |
| ALM Create*/Update*/Delete | `alm_settings/list_definitions` | definitions |
| LLM Create/Update/DeleteProvider, UpsertProviderMapping | providers, mappings | same |
| DevOps mapping writes | `dop-translation/permission-mappings` | mappings |
| Plugins Install/Uninstall/Update/CancelAll | installed, pending, updates | same |
| Rules Update/Delete | `rules/search` | rules active in the Quality Profiles |
| Project/Application/Portfolio Create/Delete/UpdateVisibility, Group and User create/update/delete, QG Delete, QP Rename/Delete | `InvalidateEntities(kind)`, every namespace declared with `DependOn(kind)` | permissions, tokens, webhooks and editors that mention the object (rule 3) |

*Pass-through writes.* Each one changes only data that no cached namespace
holds: group memberships, new rules, conditions, project↔gate/profile
assignments, application and portfolio composition, branches, tags, names,
the AI-code flag, ALM project bindings. There are two exceptions.

QualityProfiles `ActivateRule`, `DeactivateRule` and `ChangeParent` change the
rules cached under `rules/search`. `FetchVersion` only serves an entry whose
version is the one SonarQube just reported, and the version contains the
`rulesUpdatedAt` date of the profile. They rest on:

- **A2.** A write that changes the active rules of a profile, or of its parent,
  sets the `rulesUpdatedAt` of the profile to the time of the write, and the
  clocks that set this date and the `Date` header differ by less than
  `qualityProfileRulesSettleTime`. The first part was observed on SonarQube
  26.12. An entry is only stored when its `rulesUpdatedAt` is older than the
  settle time, so a later write sets another date, and the entry is not served.

The only pass-through writes that
create an object a dataset can mention are QualityGates `Create` and
QualityProfiles `Create`. They rest on:

- **A1.** SonarQube answers `qualitygates/search_{groups,users}` and
  `qualityprofiles/search_{groups,users}` for a gate or profile that does not
  exist with an error (404), and `Fetch` never caches errors
  (`../fetch-freshness`). So before the object exists, no entry for it can be
  in the store, and creating it makes nothing stale.

Under A1 and A2, every write either invalidates every namespace it can change,
changes the version of the entries it can change, or changes none. ∎

## Check

`proof_test.go` parses the client packages with `go/ast` and checks the
three-way classification above for every decorated method. A method added to
a decorated interface and left unclassified makes the check fail, so the
proof keeps up with the code.
