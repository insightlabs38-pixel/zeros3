# LR563 | Share the duplicate mark in combined tier/offload preview

[DINGO, OSDI 2026](https://www.usenix.org/system/files/osdi26-athlur.pdf) creates reuse across maintenance work; [Ahn et al., FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-ahn.pdf), §6, folds duplicate scans into an existing maintenance caller. Here the real candidate boundary is tier rebalance with offload enabled in preview only, not a new report command. Its tier observer and cold-owner observer can both process one sealed store observation. Production apply still needs its own scan after layout changes.

Against the already binary MA1710 offload baseline, alternate two native report arms (separate and shared) on 3,072 roots. Both full reports and all 28 signed survivors match. The loose-metadata control found two eligible packs; the packed-metadata control excluded its one live-manifest pack. No remote reads or writes.

| Control | Allocated MB, separate → shared | CPU ms, separate → shared |
|---|---:|---:|
| Loose manifests | 17.50 → 9.32 | 53.31 → 25.96 |
| Packed manifests | 13.88 → 7.65 | 35.44 → 18.33 |

In-process report pair only, not open/CLI or device I/O. The prototype requires the same pack state and exclusive unchanged store, bypasses reuse for apply/online modes and otherwise falls back to a fresh scan. A separate qualification wires it through the actual tier entry, checks policy and health, and preserves independent apply behavior.
