# Fetching the rules of a Quality Profile terminates and never dereferences nil

**Status:** PROVED, under the SDK contract below
**Code:** `internal/clients/instance/rules.go:94` (`FetchAllQualityProfileRules`)

## Statement

For every sequence of `rules/search` responses reporting a constant
`Total = T`:

1. `FetchAllQualityProfileRules` sends at most `max(T, 0) + 1` requests;
2. it never dereferences a nil result.

## Proof

1. Let `a_p` be the number of rules collected after page `p`. The loop
   returns after page `p` if `a_p ≥ T` or page `p` was empty. So every page
   before the last is non-empty, `a_p ≥ p` for every page that does not end
   the loop, and the loop cannot go past `p` with `p ≥ T`. If `T ≤ 0`, the
   first page ends the loop (`a_1 ≥ 0 ≥ T`). Hence at most `max(T, 0) + 1`
   pages.
2. The function reads `rules.Rules` and `rules.Paging` only when `err == nil`.
   The SDK's `RulesService.Search` (sonarqube-client-go v2.7.1,
   `sonar/rules_service.go:743-765`) sets `v = new(RulesSearch)` before the
   request and returns `nil` only together with a non-nil error, so `rules`
   is non-nil whenever `err == nil`. ∎

The proof depends on the SDK's contract: a fake `RulesClient` that returns
`(nil, resp, nil)` would make the function panic. `common.SearchPages`
handles that case explicitly, this function does not.

## Check

`proof_test.go` runs the function on 5,000 random response sequences:
reported totals in `[-5, 35)`, up to eight pages of up to eleven rules, then
empty pages. It checks the request bound.
