# DF98 ideas (beyond this batch)

1. **Admission class for the deep-verify whole pass (needs DF97).** With offloaded bytes over the disk cache
   (24 MB vs 8 MiB, raw/seed-admission.txt), a deep verify evicts the readers' hot set: the next hot read
   refetches it (4.8 MB, 20 GETs, about a tenth of the verify's own 42-48 MB). Keeping seeded pages and
   speculative fills out of eviction does not help (still 20 GETs). The evictions come from the whole pass's
   own demand reads. A protected class for those reads would be the smallest interface: a context mark the
   verifier sets, honoured by the disk cache's `put`, with no proof or plan change. It is DF97's decision
   whether a verify should ever yield cache to readers, and the payoff is one hot-set refetch per deep verify.
