# Late-initialization cases

`cases.go` wires, for each of the 25 kinds that late-initialize, the
functions its controller's `Observe` uses, exactly as the controller wires
them. `checks.go` runs each property of the `late-initialization` proofs on
all of them.

## Rule schema

Every `LateInitialize*` is a sequence of field rules of one of these forms,
where `s` is the spec, `o` the observation, and `c(o)` a condition on the
observation only:

- **F (fill):** `if s.f is unset ∧ c(o) then s.f := copy(o.g)`. "Unset" means
  a nil pointer, slice or map, or an empty string (`ProvisioningType`,
  `NewCodePeriod.Type`).
- **K (key match):** for the elements `e` of a list in `s` with `e.id` unset,
  `e.id := o.x.id` for the first element `x` of a list in `o` whose other
  fields match `e`.
- **R (replace stale):** like K, but also for `e.id` set to an ID absent from
  `o`. Only QualityGate condition IDs use it.

| kind | rules |
|---|---|
| Dashboard | F description (if `o.description ≠ ""`) |
| EmailConfiguration | F oauthScope (if OAuth and `o.oauthScope ≠ ""`) |
| Group | F description, F permissions |
| PermissionsTemplate | F description, projectKeyPattern, default, creatorPermissions |
| User | F email, local, scmAccounts (if non-empty) |
| Project | F visibility; K links by (name, url); F newCodePeriod.value |
| QualityGate | F default; R conditions[].id by (metric, error, op) |
| QualityProfile | F default; per matched rule: F severity, prioritized, impacts |
| RemediationAgentSchedule | F timezone, maxIssuesPerRun, maxOpenPRs (if non-zero); F projectSelectionMode (+ selectedProjectKeys) |
| Rule | F cleanCodeAttribute, markdownNote, remediation fields, status, type, tags (if non-empty) |
| SCALicenseProfile | F default |
| GitHubConfiguration | F enabled, synchronizeGroups, allowUsersToSignUp, projectVisibility, provisioningType, allowedOrganizations |
| GitLabConfiguration | F enabled, synchronizeGroups, allowAllGroups, allowUsersToSignUp, provisioningType, allowedGroups |
| JiraOrganizationBinding | F isTokenShared |
| License, Plugin, Portfolio, Permissions, UserToken, Webhook, ALM* | none |

The late-initialization proofs argue over the rule forms, then rely on the table for each
kind. The randomized checks run the real functions, so a table entry that
does not match the code is caught.
