# MA3060 · Qualified forward-only residual bound

[Standalone patch](sealed-df94-forward-residual-bound.patch) against
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Above the
size floor, the forward scan stops only if an all-match tail could
not improve the incumbent. Earliest ties and every backward path
are unchanged. Producer identities O and P were regenerated; the
format and encoded data remain unchanged in the tested cases.

13 focused and 13 race groups passed, including 3,080 oracle cases,
native dictionary/residual lifecycles and both Linux builds.
Exact patch reapply passed. [MA3056](../ma3056/README.md) measured
29–56% less forward kernel CPU on paired medians, or 19–53% against
the faster stock control. No optimizer-wide speed claim.
