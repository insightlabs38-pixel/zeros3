# F25B ideas and dispositions

Each entry gives the measured size of the opportunity, its cost, and a disposition. Receipts are under raw/.

- **F25B-I001: ZMF3 compact manifests.** Disposition: NATIVE, opt-in, recommended (patches/F25B-P2).
  - Measured: physical −1.0 to −6.3% on small-file families and never worse. Decode is faster; encode costs +0.4 µs per small manifest.
  - Next steps:
    - Build with go1.27 and run the old-build compatibility tests. Older builds should refuse `manifestbin3`.
    - Decide whether ZMF3 becomes the default for new stores, as ZMF2 did in DF40.
    - Extend the content-type table only by appending.
- **F25B-I002: shared-fragment and exact-probe dictionary candidates (P1).** Disposition: NOT RECOMMENDED.
  - It fails the frozen rule: the validation median is 1.000 and cold CPU is ×1.26–3.04.
  - Patch and tests are kept. Revisit only with a cheaper candidate trial, for example scoring candidates on a
    16 KiB subsample before full trials, and only where v-pako-like families (many small similar files) dominate.
- **F25B-I003: single-charge dictionary durability.** The second dictionary copy (ZSND) costs 1–5% of physical.
  - The bound: with one copy and a per-pack reference, physical would fall by that amount, but a damaged first record
    would lose the pack's dictionary.
  - Disposition: IDEA. It needs a durability argument, such as parity or a copy in another pack, before code.
- **F25B-I004: plan-cache admission and budget.** plan-cache/ is 0.8–14× the store's physical bytes.
  - jquery re-optimize, user CPU (raw/pc): 0.75 s with a full 3.4 MB cache, 17.8 s with the cache off. Without P
    entries it is 17.1 s; without F entries, 2.4 s. A 1 MiB budget keeps 0.73 MB and still takes 18.6 s on the second run.
  - So P entries carry the value, and the current eviction under a small budget keeps the wrong ones.
  - Disposition: IDEA. Admit P first, cap the cache relative to physical (for example 1×), and measure the replan
    CPU that the cap costs.
- **F25B-I005: record groups read tradeoff.** Physical −0.2 to −33%.
  - Warm page cache: reads are 2.1–3.3× slower at p50 on small-file families (more decode per read).
  - Cold page cache: reads are 0.32–0.80× deep at p50 and read 27–72% fewer file bytes (raw/reads/cold_ratio.tsv).
  - Disposition: keep it opt-in, but the read objection is regime-specific. Record groups suit stores whose working set
    does not stay cached. A per-family switch on measured cache residency, or cheaper in-group decode for the warm
    path, is the next step.
- **F25B-I006: delta frames (F25-I001).** These are bounded by the delta share of the gap, which dominates only jquery,
  esbuild and wheelbin.
  - Disposition: low priority. The 1.13–1.14 physical/solid ratio on binary families leaves at most 13% to win.
- **F25B-I007: J2 journal.** About 3× the journal bytes, +18–22% physical. Disposition: no storage case. Keep it opt-in for its other properties.
- **F25B-I008: manifest dictionaries.** A loss on every family except caniuse (−18%). ZMF3 takes most of the redundancy they targeted.
  - Disposition: CLOSED.
- **F25-I003 reconciliation.** The F25 component gain came from charging the shared component once. As engine bytes it
  is −3.6% on jquery and worse on pyreq, cratesrc, coll and gomod. Disposition: CLOSED, folded into I003 above.
- **Not reached:**
  - PMU cycle counts (no PMU on this host).
  - A go1.27 build (not installed; no download was made).
