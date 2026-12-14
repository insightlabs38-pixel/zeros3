# Recover the pinned pack audit, not the mutable development tip

The source archive is the [read-only pinned commit](https://github.com/insightlabs38-pixel/zeros3/tree/690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd).
`python3 check-root.py SOURCE.tar.gz ROOT --verify-only` verifies the existing
root Go inputs. Omit the last flag to restore missing files without replacing
different inputs. The independently fetched Git tree supplies each blob
identity. The verifier neither runs the source nor writes any Git ref.

The three libarchive fixture byte hashes are in
[MA2777](../ma2777/raw/archive-input.sha256). Resume the first absent native
phase on Go 1.27 using its existing input receipt. A paused desktop status or
a partial local log is not proof of success. Branch writes remain connector
commits on `audit/dot`, with the expected parent and the established identity.

## Prepare the audit queue on a fresh machine

Use a read-only checkout or archive of this audit commit, the exact GitHub
source tar for the pinned base above, the three original libarchive release
tarballs (compressed bytes preserved), and the official unpacked Go 1.27.0.
Run these from the audit branch artifact directory:

```sh
python3 recovery-pack-audit/prepare.py BASE.tar.gz FIXTURE_DIR /path/to/go /new/parent/run
# Only needed to generate a new source-stamped standalone patch:
bash recovery-pack-audit/build-updater.sh /new/parent/run
# For an unfinished phase only, for example:
cd /new/parent/run
bash ma2820/run.sh
```

Preparation checks every pinned input in the queue manifest, the archived fixture digests
and the pinned Go source tree; it neither runs tests nor restores old
passing markers into the new workspace. Reuse a surviving native phase's
marker only with the input key and final log intact. When only published
receipts remain, read them instead of rerunning those phases. The smoke
receipt covers preparation, idempotence and divergent input refusal,
not a fresh engine validation.

When disk space gets tight, the guarded helper only ages out files matching
Go's compiler-cache layout in this audit's dedicated cache. It never
touches source, fixtures, stored native receipts or Git. Use it at a
serialized boundary; `--dry-run` reports what it would reclaim.

For longer new matrices, `run-pairs.sh` retains a receipt per **completed
matched pair**, not per arm. The companion shell test interrupts the second
pair, verifies only that whole pair is repeated, and verifies a changed
fixture key invalidates reuse. Preserve the native run cohort and use a
real placebo control; receipt recovery alone does not make timing across
different machines comparable.

MA2855 additionally uses the exact MA2777 native pack fixture. Reuse a verified copy or regenerate the MA2777 native seed and match its 32 pack SHA-256s before the reload comparison.

MA2853 and MA2864 compare native pack trees to durable oracle receipts in this queue. MA2868 may restore an already-published MA2864 patch against the exact base, check its source blob, and run only the extra regression phase.

[Recent restore smoke](prepare-recent-smoke.txt) verified 358 upstream blobs plus 189 staged inputs on two complete preparations, including current phase directories, retained byte oracles and the published patch. It intentionally does not restore native success across workspaces.

MA2884 reconstructs the exact eleven-file DF91 overlay from the pinned original source plus one compressed, verified upstream compare artifact. It does not fetch or update a working branch.

The MA2885 seed-only recovery path rebuilds the exact small authority group fixture for MA2886/MA2888 without repeating already-published run timings.

[DF91 restore smoke](prepare-df91-smoke.txt) additionally passed two complete 304-input preparations, exact 11-file overlay identities, and current phase-directory checks without creating native success markers.

[December 14 restore proof](prepare-dec14-smoke.txt) prepared the
expanded DF91 queue twice, verified 358 base blobs and each of the
11 exact DF91 overlay blobs, and restored the fused seal and bounded
reclaim patches and the grounded compaction-threshold input receipt.
No native test success was carried across machines.

[Expanded grouped-bundle restore](prepare-dec14-bundle-smoke.txt)
prepared 369 inputs twice and verified all base and DF91 overlay
blobs. It also recovered the two released reclaim patches and the
unpublished suffix-refresh test harness with no native success
markers. Resume only absent test phases after a reset.

[Post-bundle restore](prepare-dec14-post-bundle-smoke.txt) additionally
verified the released combined bundle, exact suffix-stage receipt and
full-store warm reopen result. All 388 preparation inputs matched on
two fresh attempts; pending native phases were not rerun.

[Post-close restore](prepare-dec14-post-close-smoke.txt) reconstructed
431 verified inputs twice, including the latest combined bundle,
the deterministic grouped-handle cleanup, and the executable but
still-gated full Repack harness. No native completion receipt
was fabricated or used for an unfinished step.

For the active maintenance stages, use
`python3 recovery-pack-audit/resume-maintenance.py WORKSPACE`
with the pinned audit checkout's `queue-inputs.json`. It prints
verified durable receipts, locally complete phases, divergence,
and work still gated on earlier receipts. It does not start
commands or create native success markers. For an eligible
stage, first check for an existing native worker on the selected
computer, then run only its missing phases. A durable receipt
must match the recorded Git blobs; use it instead of rerunning
an already qualified variant after a workspace disconnect.

[Regroup recovery proof](prepare-post-ma2961-smoke.txt) revalidated
the current read-only queue twice and preserved the complete
MA2957–MA2961 receipts separately from the two pending patch
qualifications. The bootstrap source archive was reconstructed
from the immutable root files and checked against all published
Git blob IDs. A shared resume-tool update must advance its
queue pin in the same commit; otherwise preparation refuses it.

[Integrated DF92/93 recovery proof](prepare-post-df9293-smoke.txt)
prepared 998 exact inputs twice, restored the previous qualified
portfolio and newly pinned four-file root overlay, and left the
pending port and statistics phases uncompleted. Recovering a
checkpoint is not a substitute for running a new native gate.

[Latest query/inventory restore proof](prepare-post-ma2988-smoke.txt)
verified 1,232 pinned inputs twice, rebuilt the exact DF92/93
overlay and recognized the completed ordinal and tagged-query
receipts. It preserved MA2989/MA2990 as pending rather than
generating or reusing nonexistent passing phases.


For runners that consume a completed prerequisite, use
`python3 run-tools/check-stage-receipts.py WORKSPACE ma3169`.
It accepts a complete local phase or exact pinned durable receipts, and
refuses a divergent or untracked prerequisite. It does not run tests
or synthesize a `run.exit` file. If the workspace was freshly prepared,
pass `--pins` with the manifest from the read-only audit checkout. Keep
checking any native fixture the follow-up actually consumes.

Two completed cold builds illustrate why an active native queue can
be quiet: MA3174's explicit test compilation took about 128 seconds
before its three 7–9-second processes, and MA3175 compiled for about
68 seconds before three 1–3-second processes. These intervals use
the Linux log-file birth time and matching final receipt time, with
second granularity; they are neither suite timeouts nor evidence
that cloud suspension was caused by compilation. Reuse the same
input-pinned test binary for all arms and resume only failed phases.


`bash run-tools/resume-native.sh WORKSPACE ma3182` starts only an
eligible, absent shell stage. It reports durable and locally complete
stages without running them, refuses a divergent or unknown receipt,
and uses the same lock and input fingerprints as each runner. Set
`AUDIT_QUEUE_PINS` to the checked-out audit manifest if it is not already
in the prepared workspace. Preserve independent fixture checks separately.
