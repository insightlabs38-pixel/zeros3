# MA3083 · Qualified pinned LIST capture and checked fill sharing

Stand-alone `sealed-df94-list-checked-first-page-fill.patch` targets
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Candidate
Git blob `f8d722ab60f30de102cc14b95714d8ffaa5ccc0e`. Use this instead of MA3075 for the namespace
lock candidate. Do not stack stamped patches or apply over MA3067.

LIST pins the same namespace under Store.mu, then seeks outside it.
Only its first page uses a bounded per-key fill table on the existing
cache shard; regular reads and later LIST pages are unchanged.
Followers share only checked successful bytes, and retry ordinary
reads after failure. Oversized pages, a disabled cache, or a full
pending table retain the stock read path.

Nineteen normal and nineteen race groups passed, plus both Linux
builds and exact zero-fuzz reapply. The tests covered old and fresh
namespace generations, a blocked first page with Store.mu available,
both same-page sharing and distinct reads, failed-fill fallback,
the disabled cache, a bounded table, and signed pagination/errors.
MA3077/MA3079 are separate cold-burst diagnostics; no combined
throughput or default-promotion claim here.
