# MA1537: a continuously busy link can keep an old bandwidth estimate

The DF71/72 `remoteLink` updates bandwidth only when its in-flight
count reaches zero. Source-extracted deterministic replay with
overlapping successful completions confirms that the estimate stays
at zero or at a prior 20 MiB/s value throughout a continuous epoch.
Single-request control keeps the same floating-point result.

A first periodic **completion-based** candidate samples after
250 ms or 4 RTTs, at least 1 MiB completed. Four homogeneous traces
track the modeled rates to within 2.2%, after settling, across a
4x rate drop. There is no host or WAN benchmark behind those numbers.

Do not select this estimator as-is. A mixed visibility control has
a large stream providing 64 MiB/s and small completions at 8 MiB/s.
The estimator sees 8.9 MiB/s before the large request completes,
against 72 MiB/s modeled aggregate transfer. A progress-aware
measurement, or a gate that can prove sample coverage, is needed
before using a periodic signal to change request sizes. No production
change or transfer/authentication policy change.
