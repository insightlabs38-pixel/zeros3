# MA1970: Qualify guarded in-place bundle digest partitioning

Large unordered descriptor arrays are partitioned by their
first SHA byte and then fully sorted within stripes. Small,
ordered, reverse-ordered, nearly monotone and many concentrated
workloads take the standard fallback. Sampling chooses the sort
only; it never excludes or approximates any digest.

[MA1969](../MA1969/) validated exact results and contained the
important reversed-input regression found in MA1964. Native
qualification passed eight focused tests, seven race checks
and both Linux builds. Valid bundle import/export and grouped
CAS publication remained exact. Producer sums are unchanged;
arm64 was cross-compiled.
