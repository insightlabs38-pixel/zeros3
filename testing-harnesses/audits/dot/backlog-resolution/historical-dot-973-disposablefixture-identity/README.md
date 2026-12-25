# DF170-I2 independent scoped stats memo candidate

Exact DF171. Native whole reachability, list expansion, body and journal checks, per-object count, every unique digest and scope flag, physical statistics and all ordinary scan behavior are retained. The only change is avoiding repeat idempotent digest-table insertion for the verified identical complete tree prefix and scope flag already seen in this request, with a conservative 2,048-entry request-local bound. Current row totals still count every reference. Native actual same-store repeated full stats, high reuse and nonpaged/precise scopes, all StatsResult fields exactly equal to stock on pinned test-only store. Compare total CPU/allocations and retain only if material whole-path benefit. No change to verification or cumulative patch.


Exact original historical artifact sha256: b4db7ad683bd294890b657407ffec5fa06783f29df469cd4909526903b4411f5. Independent study or checkpoint; not a cumulative patch.
