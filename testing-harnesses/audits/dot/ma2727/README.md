# MA2727: Four-arm verifier attribution, no promotion

Stock sealed verifier, planner-only, full MA2717, and the same
bundle with the incumbent serial reader restored. Eight balanced
Williams blocks in each fixture/worker lane; all 192 warmed CLI
reports match their exact reference. Timings and RSS probes are
separate. See [the decision rule](DECISION.md) and full receipt.

| Arm | Decisive regression versus stock | Pair count |
|---|---|---:|
| Planner only | Unique objects, 1 worker: +20.8% elapsed, +24.6% CPU | 8/8 elapsed, 7/8 CPU slower |
| Restore serial reader | CMake mix, 4 workers: +8.0% CPU | 6/8 CPU slower |
| Full bundle | Unique objects, 4 workers: +10.9% elapsed, +9.7% CPU | 7/8 elapsed, 6/8 CPU slower |

The full bundle's serial regressions from MA2718 did **not** repeat
in this block, and restoring the serial reader did not clear the
overall gate. These four arms do not cleanly attribute the older
serial result to the serial branch. No variant met the gate across
all lanes, and none should replace the incumbent on these results.

The extra untimed runtime and child RSS probes are saved for
diagnosis. They are single observations per arm and cannot replace
the paired timing or demonstrate lower whole-command peak memory.
An isolated parallel-only ring, without either planner change, is
a narrower follow-up on a separate archive holdout.
