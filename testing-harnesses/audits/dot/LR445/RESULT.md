# LR445: no new Tier Status bitmap or label dictionary selected

Two designs help clarify the boundary of MA1177, but neither justifies
a new persistent tier-status cache.

- [CloudTS, FAST '26](https://www.usenix.org/system/files/fast26-zhang-kai.pdf)
  uses a global dictionary plus time-partitioned bitmap cross-reference
  for repeated tag queries. ZeroS3's tier status does not filter on repeated
  user tags: it reports exact pack usage from a freshly computed mark.
  MA1177 removed expensive translations, not the underlying authoritative
  computation. A global label dictionary would address a different problem.
- [CakeMask, FAST '27 spring publication](https://www.usenix.org/conference/fast27/spring-accepted-papers)
  keeps bitmap visibility plus recent deltas to optimize repeatedly updated
  columnar queries. ZeroS3 already separates transient digest marks and
  the persistent live graph for online maintenance; its one-shot tier
  status does not retain that service state across invocations. Reusing
  obsolete pack liveness solely for faster reporting is not equivalent.

**Next valid test only if needed:** isolate the native catalog pass after
binary conversion on dense/very sparse marks, against DF49's existing
online usage accounting. Count exact live and dead physical bytes, include
historical and snapshot roots, and time a one-shot CLI path before any
new cache. Do not duplicate existing namespace or remote accounting tests.
