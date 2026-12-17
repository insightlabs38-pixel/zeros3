# DF119 · Managed backup: incremental capture, restore economics, resumable restore

Baseline research/next ad28b485 (DF117_DF118_INTEGRATED), shared with DF120. Starting points: F33 (research
patch, freshness proofs, hard-link base capture), DF38 (managed owner, protected roots, exact restore).
No new dependency, no persistent format change: BACKUP.json, INVENTORY and ROOT.zbr are unchanged, so linked
artifacts are read by older binaries as ordinary files. Full remote verification stays the only proof mode.

## Engine changes (zeros3.go, managed backup section)
1. **Single-pass restore.** Restore used to hash the whole image three times: artifactCheck, then
   RemoteBackupVerify's own artifactCheck, then the copy. Now artifactHead checks BACKUP.json, the inventory
   digest and ROOT.zbr; the copy hashes every file against the inventory; the *copy* is checked (stubs vs root)
   and its remote objects are read back whole with a cache-free client before rename. Same proof, applied to the
   bytes actually installed. `remote backup verify` is unchanged (one local pass + full GET).
2. **Batched copy durability** (capture and restore). Up to 256 written files stay open and are fsynced by 4
   workers on their own descriptors before close; the first error is sticky and fails the run; nothing is
   registered, checkpointed or renamed before the flush succeeds. Constants, not knobs.
3. **Resumable restore.** Staging is `DEST.restoring-<backup id>` beside a flock'd `.lock`. After each flushed
   batch a sealed RESTORE-PROGRESS.json records the artifact (record seal, inventory digest) and the durable line
   count. A rerun re-hashes kept files below the checkpoint (mismatch → copied again), copies the rest, removes
   any entry the inventory does not name, and drops the checkpoint before the mode step (reader state, local
   recall, owner takeover); an invalid checkpoint discards the staging. A panic (crash) leaves staging; a
   returned error removes it as before.
4. **`backup create -base ARTIFACT`.** Base must be a completed artifact the registry lists with the same root
   and inventory, same repository/store, not the destination, inventory digest intact; checked before anything
   is written. A file is linked only when the store file hashes to the base's inventory line for the same path
   and the *link* (not the base path) hashes to it too; otherwise it is copied (counted as base_mismatches).
   The store is never linked; REMOTE-MANAGED.json is never linked. Remote objects are still read back in full.

## Results (code/zeros3_df119lab_test.go.txt, ab.sh rotation; raw/lab-ab.jsonl, raw/lab-full.jsonl)
Authentic histories: dev = Go src {crypto,net,go,cmd/compile} 1.24.7 → 1.25.1 → 1.27.0 (local+remote mix);
held-out = CPython 3.11 → 3.12 → 3.13 stdlib .py (stays local); G1 is a generated sparse edit (every 97th file).
Steps B0 (s0), B1 quiet, B2 edit, B3 next release, B4 next release + prune keep-last 1 + gc; 3 rounds,
median [min..max]; base = baseline binary (6 runs incl. A/A slot), new, new+base.

| family | metric | baseline | DF119 |
|---|---|---|---|
| go | reader restore R4: wall / read | 0.313 [0.279..0.324] s / 251.5 MB | 0.149 [0.134..0.169] s / 85.4 MB |
| go | local restore R4: wall / read | 0.290 [0.250..0.346] s / 251.6 MB | 0.211 [0.197..0.224] s / 168.6 MB |
| py held out | reader restore R4: wall / read | 0.111 [0.101..0.121] s / 84.5 MB | 0.052 [0.047..0.061] s / 28.2 MB |
| go | 5 generations allocated (`-base`) | 204.2 MB | 72.8 MB (36 %) |
| go | B1 quiet / B4 device writes | 29.2 / 71.2 MB | 0.1 / 26.6 MB |
| py held out | 5 generations allocated / B1 writes | 83.6 MB / 11.9 MB | 29.0 MB / 0.0 MB |
| go full src (240 MB artifact, 2 rounds) | reader restore wall / read | 0.76, 0.73 s / 720 MB | 0.37, 0.48 s / 240 MB |

Tradeoffs and limits:
- `-base` reads more: the store file and the linked file are both hashed (go B4 93 → 138 MB read; held-out
  29 → 48 MB). Wall on this page-cached host is unchanged to slightly worse (go B2 0.104 → 0.119 s, B3
  0.123 → 0.137 s, no overlap; B4 no difference). It buys device writes and retained space, not time here. Without
  `-base` capture is the incumbent copy (fallback).
- Batched durability: no measured difference in create or restore wall on this host (virtio disk, cheap fsync;
  `new` vs `base` B0..B4 overlap). Kept because it is the checkpoint unit for resume and costs nothing measured.
- First verified read after a reader restore: 0.035 s (FR4, 240 MB). RTO is the restore itself; serving straight
  from the artifact would still need the full hash pass the proof requires (≈ the remaining single-pass cost),
  saving only the write. Not built: it also needs a read-only store open mode.
- Remote proofs (details below): no freshness or provider-trust mode was added. The GET-per-object cost in create/verify/restore
  is the DF38 contract; F36's LastModified/multipart counterexamples and ETag≠SHA-256 mean any freshness proof is a
  different, weaker contract. Redundant *local* verification was removed instead.
- Appended-file block reuse: not material here. Between generations the changed local files are new packs
  (linked from then on) and the journal (visibility.log ≈ 0.5 MB); go B4's 26.6 MB of writes are new packs.
- Restore lock fix found in self-review: the lock is created after the destination's parent (tested).
- Untouched-step note: G0 ingest+offload on the 240 MB case measured 3.07 s (baseline binary) vs 2.64 s (DF119
  binary) in both rotations; DF119 changes nothing on that path and claims nothing for it.

## Remote proofs, sampling and rolling refresh (B)
- Measured (raw/sampling-model.txt from lab-full): every create, verify and restore reads each remote object the
  artifact names exactly once (GET bytes / object bytes 1.0001–1.0002; the rest is registry and root manifest).
  Within one operation there is no redundant remote read left to remove at the same contract; the only repeat is
  across operations (B1 quiet re-reads the 11.1 MB B0 read), which only a freshness contract could skip.
- TestDF119RemoteProofFaults (restore's proof now runs on the verified copy, so it is pinned there): skewed and
  multipart-style Last-Modified/ETag on every payload response and a refused LIST still verify and restore
  exactly; a same-size change, a provider-side replacement served with its old ETag/Last-Modified/length and a
  missing object fail verify, reader and local restore with no destination, no staging and an unchanged artifact;
  a released backup fails verify and reader restore. A skip-remote-verify mutant fails it.
- Spot sampling vs rolling refresh (model, code/sampling_model.py; restic `check --read-data-subset` offers both:
  `n/t` parts and random `x%`): a random fraction f detects one damaged object with probability f per cycle
  (f=0.1: 35 % still missed after 10 cycles) and proves nothing about any unread object; oldest-first rolling
  bounds detection to ⌈1/f⌉ cycles at the same bytes as one full pass per 1/f cycles. Neither is a full verify; no
  mode was added, and full verification stays the default and only proof.
- Memory and temporary space (from the code, not measured): capture and restore stream the inventory; at most 256
  written files stay open per batch; a resumed restore keeps the set of inventory paths in memory for its stray-
  entry scan. Restore's staging is the only extra space (one copy, renamed into place); after a crash it is kept
  for resume until rerun or removed.

## Correctness evidence
TestDF119BaseCapture (link sharing, refusals before any write: dest, missing, staging, foreign repository, altered
inventory, released; damaged/missing base files copied; deletion of released base dirs keeps derived generations
valid; damage to a shared inode fails verify and restore of every generation sharing it, leaving no destination),
TestDF119BaseCaptureCrash (crash at captured/staged/committed with -base), TestDF119RestoreResume (crash at a
checkpoint, reader and local; tampered and planted staging; damaged checkpoint; concurrent restore lock; damaged
artifact leaves nothing), TestDF119DurableBatchError; with DF120: TestDF119RepairRestoredLinkedArtifact (each pack
of a store restored from a -base generation lost and peer-repaired, manifests included; artifacts' bytes, link
counts, remote verify unchanged). Mutants killed: unhashed link, no planted-entry scan, reuse without re-hash.
Focused regression: raw/focused.txt. Crashes are in-process panics at hooks (process-kill model), not power loss.

## Not claimed
No independent failure-domain protection: managed backups, linked or not, protect against ZeroS3's own
collection, not bucket loss (DF120 owns independent domains).
