# MA2528: preregister a two-stage source-describe crossover model

Input is the exact MA2526 signed response-size table. Once the
destination roster is compact, the source can still dominate the
independent-link path. A counterfactual first probes the complete
object equivalence fields on both peers plus one source chunk-count
word, finishing without a full source descriptor only if all objects
are equivalent. Non-equivalent entries use an ordinary full source
descriptor in an additional request. The solver explicitly charges
that extra round trip and compares shared versus independent link
service.

Use **byte-weighted** equivalence rate, not number of keys. The compact
source size is an estimate based on the measured projected destination
shape and a small per-item chunk-count allowance. This excludes extra
authentication CPU, version-tag validation, new envelopes and
cross-window scheduling; it is an optimistic crossover screen, not an
engine experiment or a change to revision-consistency rules. Do not
select two-stage probing for workloads below the crossover.

Open requirements for any native follow-up: keep the full source path for
changed entries, preserve destination ETag preconditions, and use the same
complete equivalence rule for metadata-only changes. A skipped projected
row must still carry and validate the exact chunk count for reporting.
Older full-format replies must remain useful without another request.
Do not combine this question with a change in hashing or in the captured
revision contract.

Screen result: at equal independent 5 MiB/s service, the first profitable
byte-hit percentages in this optimistic model are 12% (CMake) and 26%
(curl) at 7 ms RTT; at 25 ms they rise to 34% and 76%. At 75 ms only
the all-hit curl case wins, because it avoids the follow-up entirely.
Read with [ParaSync's phase-dependency analysis](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
and [HATS's resource-dependent replica scheduling](https://www.usenix.org/system/files/fast26-ren.pdf):
neither validates a new ZeroS3 protocol. Use real mixed-window planning
to check extra destination lookups and the model's optimistic assumptions.
