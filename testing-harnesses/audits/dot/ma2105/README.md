# MA2105: allocate pin prefetch worker slots only when used

Base `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine `3b562d356a349a734705ac68eb4d5448d39b28fd`.
A warm pin request that takes all chunks inline from the verified cache
doesn't allocate a four-slot worker semaphore. The cold path creates it
before launching its first worker, with the same capacity and ordering.
No changes to offset lookup, admission, verification, or persisted bytes.

MA2100 measured about one allocation and 109–113 bytes saved per exact
signed warm range, not a general throughput change. This small patch
passed genuine cold and warm pin checks, both existing DF70 and DF79
counter/flight cases, exact end-to-end release proof and race checks,
both Linux builds, and fresh pinned application.
