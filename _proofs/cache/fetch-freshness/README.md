# Fetch never serves a failed, cancelled or pre-invalidation result as fresh

**Status:** PROVED
**Code:** `internal/clients/common/cache/fetch.go:25` (`Fetch`),
`fetch.go:94` (`FetchWithResponse`)

## Statement

For an enabled store and a key `k`:

1. *Errors are not cached:* if `fetch` fails, the next `Fetch(k)` calls `fetch`
   again.
2. *Cancelled results are not cached:* a value obtained while the caller's
   context was cancelled is not stored.
3. *Invalidation wins:* once `Invalidate` covering `k` has returned, no
   `Fetch(k)` that starts afterwards returns a value obtained by a `fetch`
   that started before the invalidation. This covers both cache hits and
   coalescing onto an in-flight call.
4. *Leader-only response:* `FetchWithResponse` returns the real
   `*http.Response` only to the caller whose `fetch` ran. Other successful
   callers get `HitResponse()`, and failed followers get `nil`.

## Proof

1. On error, the singleflight function returns before `store.Set`. Nothing is
   stored, so the next `Get` misses.
2. `store.Set` is guarded by `ctx.Err() == nil`, checked after `fetch` returns.
3. Let `F` be a `fetch` started before the invalidation, by a caller whose
   `Get` returned generation `g`. Let `C` be a `Fetch(k)` started after the
   invalidation, whose `Get` returns `g'`. By `../store-generation`, `g' > g`
   and `F`'s `Set(k, ·, g)` fails, so `C` cannot hit a value stored by `F`.
   Values stored before the invalidation were removed by it. `C` cannot join
   `F`'s flight either: the flight key is `k.String() + "\x00" + g`, and keys
   are unambiguous (`../key-injectivity`), so `C`'s flight key
   `k.String() + "\x00" + g'` differs. A follower that joins `F` before the
   invalidation shares `F`'s result, which is correct, since it was not yet
   stale when the follower started.
4. singleflight runs the function in the leader's goroutine only. The closure
   in `FetchWithResponse` is the only writer of `resp`, so `resp` is non-nil
   only for the leader. A caller that re-fetches after a leader-context
   failure runs `fetch` itself and becomes a leader. ∎

## Check

`proof_test.go` runs a deterministic scenario for each property, with
`fetch` functions that block on channels so that the interleavings are forced.
