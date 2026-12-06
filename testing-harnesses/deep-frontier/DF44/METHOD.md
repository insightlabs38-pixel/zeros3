# DF44 method

1. Reconcile: DF43 closed DF43_PARTIAL at 1d9128d5 (engine 5f0c4694). Read DF23/25/29/30/33/35/40-43 READMEs and
   IDEAS hand-offs to DF44 (D41-I3/I4, D42-I3/I6, D43 handoff), Dot FINDINGS (read-only), F21 close.
2. Phase A (dev, local corpora only: Go toolchain sources `g-small` 3,143 files <= 4 KiB, `g-net` 460 files,
   F16 synthetic 20,000 x ~1 KiB): the F16 cost harness (DF35 copy plus CPU profiles of the maintenance and cold
   steps, and a cold-tier lane) attributes bytes by class and CPU by function, on the incumbent engine.
3. Screen in a scratch package against `compress/flate` level 6 on 2,000 real files: ratio and ns/record for chain
   depths 8-128 (`raw/dev/screen.txt`), random roundtrips through `compress/flate`.
4. Native integration; unit tests, fuzz; dev A/B (2 alternating reps, `raw/dev/dev1-*`).
5. Freeze (FROZEN.md, commit 49e885a) before fetching h44; 3 interleaved reps; `code/cmp44.py` medians.
6. Qualification on the final identity: fast, root-qualify (strict), authority (both lanes, G1), targeted race,
   fuzz, mutants, static checks, previous-binary read of a DF44-written store.
Timing hygiene: one 4-vCPU host; no other heavy job during A/B lanes; page cache not dropped.
