# MA3228: Sealed small-pin point authority proof

Exact owner e2a62797, original engine f116e8fe. Stamped engine
8da83e07f2ee0819d9dd9bf153808bab80025c20. Standalone alternative
to MA3209, not another layer on top of its or MA3217's stamp.

Copy/Restore keep the original routing decision and independently
load the proved root. A checked pin with no bases, zero depth and
up to 16 pieces checks the original binary digests and lengths
in order. Every other form seeds the unchanged walk with that
same proved root, so switching from pin to delta after routing
does not add a third root read. Whole-store Verify/GC unchanged.

Six focused and six race groups passed, including exact failure
identity for physically missing/short components and a wrong
manifest length, a deterministic pin-to-real-delta transition,
and original Copy/Restore and missing-base refusal. Both Linux
builds, producer stamp and exact forward/inverse passed.

180 interleaved method samples: allocation 26–59% lower at 1–16
pieces, within 0.1% of unchanged at 17. Grouped elapsed medians
0.67–0.82× original; legacy 0.81–0.98×, with a few shapes near
duplicate-stock spread. These are proof costs, not HTTP latency.
No broad 139-piece optimization or format change is included.
