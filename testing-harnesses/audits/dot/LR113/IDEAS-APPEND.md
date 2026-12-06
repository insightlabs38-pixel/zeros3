# Follow-ons

- MA176: adopt the proven flat signed-list path with exact issues and
  [] for an empty list. Preserve old handling on snapshot-page stores.
- For pages, cache only parsed immutable content within a scan and
  retain bounded memory. Re-read/re-hash every required page before
  reusing rows, and recompute each descriptor's distinct portable
  identity before returning any summary.
- Avoid changing maintenance or destructive reachability policy in this
  optimization. Candidate side benefits belong in independent tests.
