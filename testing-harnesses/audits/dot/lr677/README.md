# LR677: can a slow admission controller beat either fixed gate?

[Merlin, OSDI 2026](https://www.usenix.org/system/files/osdi26-li-liujia.pdf)
shows that thresholds can adjust without replacing the base policy.
[Learning-Augmented Heuristics, OSDI 2026](https://www.usenix.org/system/files/osdi26-xia.pdf)
compares per-miss and periodic control, including risks from fine-grained
noise. [HARE, FAST 2026](https://www.usenix.org/system/files/fast26-ye.pdf)
uses ghost measurements to estimate storage demand across cache sizes
and explicitly distinguishes cache use from other resource pressure.

Test the small transferable idea, not the papers' full algorithms:
leave ZeroS3's resident LRU, first-sighting ghost policy and exact
memory accounting intact. Compare normal narrow-weight admission and
the older eligibility gate, against a controller that rolls past
64/256/1,024 requests and switches only with a 2% decrease in the
counterfactual operation count. This is a test-only offline controller
that uses two metadata shadows plus one independently evolving active
cache; no state is copied into the active cache when changing policy.

The 77 immutable compiled programs are genuine curl, nginx and zstd
release programs. Four constructed orders vary loop persistence, scan
pollution and phase duration. All states use native LRU code and
validate the working-set cap. Missed program operations and encoded
bytes are deterministic exposure proxies. They are not wall time,
pack traffic, or end-to-end CPU. No workload features use future
requests. A later signed replay is warranted only if a stable margin
remains across orders and differently held-out release paths.

## Result

All 144 native evaluations stayed within the byte budget, with 6,144
requests per arm. The phased controller beats the better static gate on
only 1/16, 2/16, and 1/16 cases for 64, 256, and 1,024 request epochs.
The worst deterministic operation exposures are respectively 68.3%,
11.1%, and 24.6% higher than the better static policy. No epoch reduced
compile calls below the better static policy in any case. The 32 KiB
long-shift trace is the one meaningful candidate win at 64 requests
(2.6% fewer operations); at 96 KiB the same controller delayed a useful
stricter gate and regressed. At 64 and 120 KiB both eligibility choices
were identical on every trace, so the extra metadata buys nothing.

This tests a lightweight transfer from the papers, not a reproduction
of their algorithms or a rejection of cache adaptation generally.
Do not add shadow maps or an adaptive gate to ZeroS3 on these results.
Current priority: shrink existing metadata without changing admission.
