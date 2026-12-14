# LR849 · Publication-unit duplicate frame bytes

[XLL (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
removes duplicate payloads across durable layers with an explicit recovery
and lifetime protocol. [BtrLog (PVLDB 2026)](https://arxiv.org/pdf/2606.27051)
separates critical appends from archived segments, and [Oxbow (OSDI 2026)](https://www.usenix.org/conference/osdi26/presentation/kim-jongyul)
separates its fsync and background work with staging. The DF94 publication
unit's copy of visibility frames is not redundant until its durability
handoff; do not remove or externalize that copy as part of this audit.

Measure the reversible compression upper bound using authenticated units
captured from live ordinary PUTs and signed bulk deletes. Use J1 units and explicit J2 as the native zero-unit split control,
actual curl/CMake names and seeded high-entropy keys. Verify that each
captured unit's frames match visibility.log at its asserted offset, and
that every shadow encoding reconstructs the exact bytes. Charge an
unchanged unit envelope plus hypothetical length, and keep tiny bypass,
payload savings, isolated compression cost, and whole-store charges apart.
No production encoding, authentication, crash/recovery or lifecycle change.
