# Paginated reads return the whole dataset, in order, with the fewest requests

**Status:** PROVED, for servers that page consistently
**Code:** `internal/clients/common/pagination.go:58` (`FetchAllPages`),
`pagination.go:79` (`FindInPages`)

## Statement

Let a server hold a sequence `D` of `n` items and page it consistently: asked
for page `p` with size `q`, it uses `c = min(q, M)` for some maximum `M ≥ 1`
and returns `D[(p-1)c : min(pc, n)]` with `Paging{PageSize: c, Total: n}`.
Then:

1. `FetchAllPages(q)` returns exactly `D`, never `nil`, after
   `max(1, ⌈n/c⌉)` requests;
2. `FindInPages(q, match)` returns the first `D[i]` with `match(D[i])` after
   `⌊i/c⌋ + 1` requests, or `found = false` after `max(1, ⌈n/c⌉)` requests
   when no item matches.

Every `Observe` that lists a SonarQube collection relies on (1). Missing
items would read as "does not exist" and trigger a re-create.

## Proof

1. Induction on `p`: after page `p` the accumulator holds `D[0 : min(pc, n)]`,
   since each page appends the next slice. The loop stops after page `p`
   exactly when `n ≤ p·c`, that is at `p = max(1, ⌈n/c⌉)`, when
   `min(pc, n) = n`. If `n = 0` nothing is appended, and the `all == nil`
   branch returns an empty, non-nil slice.
2. Pages are visited in order and items within a page in order, and the visit
   returns `true` at the first match, which stops the walk. So the item
   returned is the first matching one, and page `⌊i/c⌋ + 1` is the last one
   fetched. Without a match, it is (1)'s walk. ∎

## Check

`proof_test.go` runs both functions against the server model above for 5,000
random datasets, page sizes and maxima, and compares results and request
counts with the formulas.
