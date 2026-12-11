# MA1697 | Qualified DF77/78 listing and GC allocation portfolio

Pin: `6f3505b4ce112793e6ea6245bd2485b0f8933416`, source blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Use the complete patch to that pin or the exact incremental from tested MA1693, not both. Components can also be applied separately with a new final producer seal.

Includes:
- Bounded first plain LIST reservation, private stored/decoded buffers and compact decode isolation; exact signatures and manifests unchanged.
- Private verified per-worker reachability buffers; retained verdicts own their bytes.
- Exact sorted dry metadata walk without path allocation/retention; apply is unchanged.
- Direct unobserved/offline current-root step projection with the same per-row decoder; online and locality-observed paths retain the incumbent. Direct history, new cache policy, parallel LIST, and lifetime layout are deliberately not included.

17 focused tests, 16 race tests and both Linux builds. Exact verified verdicts, raw/compressed signed results, physical roots with overlay, stock pagination, GC scope and before/after scratch apply, plus the normal rotated mark reference. Producer checksums unchanged; zero-fuzz replay reproduces the compiled source from both inputs. [MA1698](../MA1698/RESULT.md) measures all selected GC changes together.
