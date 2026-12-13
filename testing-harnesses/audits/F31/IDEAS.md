# F31 ideas (future research beyond this audit's scope)

1. **Scan-resistant deep verify.** Deep verify takes about 2.3 cores and pushes foreground data out of the chunk
   cache; the CPU governor won read p99 0.81-0.82 under a 1.5-CPU quota only by making verify 1.33-1.64x
   slower. Reading verify bodies around the cache (no admission of verify-only chunks, or a small private
   window) might keep most of the p99 gain at no verify cost. Beyond scope: it changes verify's read path and
   its proof timing contract (DF88), which F31 was told not to change.
2. **A memory-pressure signal that ignores page cache.** Under a memory cgroup, PSI memory fired 13-32 times per
   run from page-cache reclaim while Go memory sat under 0.9 of the limit, and shrinking Go caches on that signal
   cost maintenance p99 (1.20-1.27x). A signal built from the cgroup's anonymous memory and Go's own memory
   classes (cgroup v1 memory.stat and v2 memory.stat differ) needs a cross-kernel study that one v1 guest cannot do.
3. **Write-cost-aware ingest admission.** Past about 900 req/s the single store writes 6-8 GB per 40 s while CPU
   stays under 2.5 of 3 cores; the knee looks write-bound (inferred). Admitting large PUTs by bytes in flight
   against a measured device write rate, rather than by request slots, could move the knee. Needs a disk whose
   write rate can be varied and measured, and multi-store shared-disk runs; this guest has one local disk.
4. **Cross-process arbitration on a shared host.** Four stores in four processes cost about 150 MiB RSS each and
   ran independent maintenance with no harm on this guest. Whether a host-level budget helps when stores share a
   slow disk or a remote link, or when one tenant's maintenance meets another's foreground, needs a multi-tenant
   or multi-host rig.
