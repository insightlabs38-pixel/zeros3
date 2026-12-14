# MA3263: Same-range hedge sharing, gated on a replicated witness

Start only if MA3260 reproduces duplicate same-page hedge GETs on
the exact DF97/98 owner. [The Tail at Scale](https://research.google/pubs/the-tail-at-scale/)
motivates controlling redundant requests, while [FAST 2026's distributed scheduling study](https://www.usenix.org/system/files/fast26-ren.pdf)
motivates checking foreground delay and background work separately.

Use one **in-flight** operation per exact (remote instance, object
key, object size, pending page range and owner generation) when
the existing pricing chooses a hedge. Keep verified-data ownership
with the original fill: no cache publication, no LRU or admission
touch, no lasting cached result from the hedge. Share only the
result of the currently running GET, not an expired result from
another fill. Waiters may still take the original pages; a
failed hedge must not fail a reader whose original fill succeeds.

Price attempted bytes and request slots per upstream GET. Keep
the existing wire accounting meanings; do not let queueing the
same group reserve more than once. Require exact same-page and
disjoint-page data, one shared upstream GET in the same-page case,
failure fallback, closing-store drain, and no regression to the
owner-only control. Measure concentrated vs spread demand under
real signed loopback before any default. Cancellation/context
changes unrelated to shared ownership stay separate.
