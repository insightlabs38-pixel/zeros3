# MA3790: authentic Git Resolve work ceiling

Two strict Git-accepted packs from three pinned source snapshots contain
the same 13 objects. Every resolved object ID matched Git independently
in ordinary and race. The default pack has five REF deltas and eight
full objects. Its four full leaves account for only 135,149 of the
5,477,356 plaintext bytes in full entries (2.5%). In contrast, the
no-delta pack has 16,069,631 plaintext bytes in leaf roots. In normal
runs Resolve allocated about 16.4 MB on the full pack; race allocated
32.9 MB. No decode or check has been removed.

[Git pack-object documentation](https://git-scm.com/docs/git-pack-objects)
separates pack generation, reuse and dependency depth. The 2025
[Software Heritage source-compressibility study](https://www.dicosmo.org/Articles/2025-04-16-JSS-final-published-open-access.pdf)
compares delta-based source archives to other compression schemes; its
format-level compression ratios do not establish ZeroS3 ingestion CPU.
Treat the tested single-source-family leaf rates as a ceiling, not a
prevalence estimate. MA3818 separately prices streaming verified root
hash input (not skipping either inflate) on REF, OFS and no-delta packs.
