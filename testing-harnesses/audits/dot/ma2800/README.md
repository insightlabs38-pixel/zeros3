# MA2800: standalone, remote-guarded small-piece scheduling

Exact reusable patch on the pinned engine. Skip speculative workers
for pieces ≤256 B on local reads. If any remote pack body is
registered when that prefetch call begins, keep the original
prefetch behavior. This conservative process-wide condition does not
alter delivered records, SHA verification, or storage formats.

The four-arm signed comparison used the exact owner, identical owner
placebo, earlier unguarded skip, and sealed guarded source. All 13,824
timed responses were exact. Guarded CPU 0.535–0.678× in the tiny-piece
fixture (5–6/6 wins per condition); wall 0.797–0.888×. Some warm tiny
allocation grew 2–3%. This is not a throughput claim for normal CDC,
rotating disks, or WAN reads.

The guard test confirmed on-demand fetch when local and a real worker
after remote registration, with exact bytes in both cases. Existing
remote offload/read/recall/collect smoke, natural-version and wide
signed checks, 576 concurrent race signed responses, repeated-span
admission, and both Linux builds passed. Same producer identity and
zero-fuzz seal. No product code changed on audit/dot.
