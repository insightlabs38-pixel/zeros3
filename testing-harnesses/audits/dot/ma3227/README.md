# MA3227: Split cold roster capture from detached arena build

Capture only immutable identity fields under Store.mu and then sort and
copy key bytes outside it. On both real path families 120 flat pages
per lane matched the live selector, and a forced post-capture insertion
did not change the returned snapshot. A fresh capture saw the new row.
Exact logical cap and fallback still used.

Three-repeat native cold method medians:
- Six-tenant curl: lock 24.0→9.87 ms, total 47.4→29.5 ms,
  allocated 3.59→13.38 MB.
- Six-tenant libarchive: lock 1.60→1.91 ms, total 5.89→9.01 ms,
  allocated 1.40→4.05 MB.
- Single-tenant controls did not establish a consistent advantage.

Lock time is not signed PUT latency. No default change: the
temporary header growth substantially raises allocation and the
curl lock benefit does not generalize. MA3232 tests a bounded
single-bucket sizing hint with a multi-bucket sparse control.
