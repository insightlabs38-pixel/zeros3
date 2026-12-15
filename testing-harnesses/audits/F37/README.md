# F37: Independent fault domains, repair and recovery architecture

Engine pin: research/next `619728c8156c3cf814211c0eee9e356c83e35194`, read-only (same pin as F34 to F36).
Head `398d6efaf` is a cross-check only. Branch `audit/f37-fault-domains-repair-recovery`, this directory only.
Nothing here changes the engine, main or research/next. The one engine change is a patch file, tested in
disposable worktrees.

## Verdict

**Repair, not redundancy, is where ZeroS3 loses today, and both of its repair faults can be fixed cheaply.**

1. **A lost pack that holds manifest records cannot be repaired today (measured).** Small manifests live as
   inline records in packs. When such a pack is lost, `zeros3 repair -from PEER` cannot name the chunks of the
   manifests it can no longer read, so it fails. This happened for every pack of both real held-out stores:
   27 of 27 single-pack losses failed at the pin and 11 of 11 at head. Patch 01
   (`patches/01-repair-lost-manifests.patch`, +114 lines in zeros3.go, +193 lines of tests) fetches those
   manifests from the peer by the digest the journal records, verifies the bytes, publishes them as manifest
   files, then repairs the chunks they name. With it, 27 of 27 pass (and 11 of 11 at head), and the
   *unpatched* pin binary's deep verify accepts every result. On a sample of 33 of the synthetic store's 347
   packs, the pin failed on the 6 packs that held manifests (39 to 208 each) and the patch repaired all 33.
2. **Peer repair is slow because it hashes the whole store twice, not because of the network (measured).**
   On a 2.1 GB held-out store, repairing 4 lost packs (14.6 MB) took the incumbent 5.5 s and 19 s of CPU. The
   two deep scans made up all of it; raising the peer delay from 0 to 10 ms added 3%. A targeted repair
   prototype (presence scan, scrub-named packs, bulk fetch, batched publish, deep check of the affected
   objects only) did the same repair in 0.30 s and 0.6 s of CPU (0.05x), with the first damaged object
   readable after 0.10 to 0.15 s instead of 1.4 s. With the incumbent's full deep verify added back for the
   same guarantee, it still takes 0.8x the time. Every run passed a full deep verify and read every object.
3. **At a 25% space budget, cross-pack Reed-Solomon coding protects against any single lost pack on all
   three held-out stores, and replication cannot (modelled on real layouts, checked physically).** Spending
   the same 25% on copies of the riskiest packs still leaves a 50 to 72% chance that losing one pack loses
   data. `stream-rs2` (RS(8,2) over variable-size packs laid end to end, no padding) leaves 0%. The frozen
   candidate (`sizeaware-rs2`) was the wrong design and failed its hypothesis on both real stores: it spent
   its budget copying the largest packs. The physical prototype rebuilt real packs byte for byte from parity,
   exactly as the model predicted, and the unpatched engine accepted them.
4. **The price of coding is churn.** ZeroS3 rewrites packs often (3.7 to 4.5x the final bytes over the real
   histories). Parity keyed to packs must follow every rewrite: 28 to 36 bytes of I/O per final byte, against
   3.7 to 4.5 for keeping a pack copy. Keying parity to chunk records and rebuilding it lazily cuts that by 62
   to 71%, but keeps dead bytes of 1.6 to 1.7 times the store's size pinned until the next rebuild.
5. **Nothing local survives the loss of the local domain (modelled).** Under the assumed risk rates, a copy
   in an independent second domain cuts expected bytes lost per year 280 to 1350 times (to zero in some cells); the best local scheme
   at a 50% budget cuts it 2 to 4 times. No independent second domain exists in this lab, so that claim is
   modelled and the physical second-domain claim is evidence-blocked.

The recommendation: adopt patch 01 (a correctness fix), build targeted repair into the engine as the default
path when a scrub or a presence scan has located the damage, and treat cross-pack coding as a tier-level
option for stable, rarely rewritten data (old or offloaded packs), not for the hot churning tier.

## Fault model

Fault domains used throughout (code: `protect.DomLocal`, `DomBucket`, `DomSecond`):

| Domain | What shares it | What it loses at once | Real in this lab? |
|---|---|---|---|
| 0 local | the store directory, its filesystem, its disk | everything not held elsewhere | yes (disposable copies) |
| 1 bucket | the remote offload bucket (packs offloaded by age) | every offloaded pack body | modelled (F36 used a lab S3; no billable bucket here) |
| 2 second | an independent second store or site | whatever is only there | **modelled only; evidence-blocked** |

Failure classes inside a domain, each driven against real pack layouts:

- `single`, `multi2`, `multi3`, `multi5`: whole packs lost (deleted file, dead disk region).
- `sector64`: 64 random 4 KiB sectors lost across packs and parity (latent sector errors).
- `meta`: pack headers, indexes and footers lost (the parts that make the rest unreadable).
- `cohort`: every pack written in the same second lost together (a correlated write burst).
- `parity+1`: one parity shard lost, then one data pack (repair after protection decayed).
- `local`, `bucket`: a whole domain lost.

Annual risk sets (`low`, `mid`, `high`) combine pack loss, sector errors and
domain loss rates. They are assumptions chosen to bracket published field
rates, not measurements, and every result that uses them is labelled modelled.

## Architecture map (pin 619728c81)

| Concern | Where | What it does today |
|---|---|---|
| Chunk store | `casPublish` zeros3.go:1439 | publishes staged chunks in batches; loose chunks live under `chunks/`, packed ones in `packs/<id>.pack` (hot, warm, cold) |
| Pack verification | `verifyPackFileReport` :3940 | checks header, every record header and payload hash, index and footer; reports each damaged record by index |
| Pack parity sidecar | `encodePackParity` :4382, `installPackParity` :4569, `runPackParity` :138256 | an optional per-pack XOR sidecar over 8 blocks of 1 MiB; repairs one damaged block per 8 MiB stripe of that pack; it cannot rebuild a lost pack |
| Manifests | `loadManifestBytesV` :18088 | small manifests are inline records in segments and packs, keyed by their SHA-256; larger ones are `manifests/<uuid>.json`; a loose CAS copy is never consulted |
| Liveness | `computeReachability` :36070 | walks every current, historical, multipart and snapshot root; `deep` re-hashes every chunk |
| Verification | `Verify` :39781 | full scan, optionally deep |
| Scrub | `runScrub` :71755, `runScrubRepair` :65467 | physical scan of packs; offline repair of indexed raw or DEFLATE records from a scrub report |
| Peer repair | `repairFindingsWithAuthority` :64896, `repairFromPeer` :65135, `fetchRepairChunk` :65052, `casRepairPublish` :65012 | deep reachability scan, bulk or per-chunk fetch from a trusted peer, per-chunk stage+fsync+publish+re-read, then a full deep verify |
| Peer serving | sync chunk endpoint | serves any digest it holds, inline manifest records included |
| Remote offload | F36's subject | moves old pack bodies to a bucket; the bucket is one more domain, not a backup of the local one |
| Backup (DF38) | bundle export | a point-in-time copy; protects only what it captured, and only if it is stored in another domain |

What the map shows: the store knows exactly which roots reach which chunks
and where each chunk sits, but protection is either nothing, a per-pack
sidecar that cannot survive the loss of its pack, or a whole second copy.
Repair always pays for a full deep scan twice, whatever was damaged.

## Prior-work crosswalk

| Earlier work | What it settled | What F37 adds |
|---|---|---|
| z4/p1c DURABILITY_MODEL.md:50 | records "an inline manifest has no repair path (same as a lost manifest file today)" as a known limit | measures it on real stores (every pack holding manifests), fixes it (patch 01), verifies the fix |
| Pack parity sidecar (DF-era) | single-block repair inside a pack | shows why it cannot cover pack loss and what cross-pack coding costs |
| F34 | range reads and reconstruction cost | repair time to first read uses the same idea: rebuild what a reader needs first |
| F35 | the write path is CPU-bound (hashing dominates) | repair is CPU-bound too, by whole-store hashing, not by the network |
| F36 | remote cold tier economics; proof freshness is a hidden cost; bucket is a separate domain | lifecycle cost of coding under repack churn, reconciled with F36's offload split; the bucket counted as its own domain |

## Literature

- Reed and Solomon (1960); Blömer et al. (1995) for Cauchy Reed-Solomon; Plank's tutorial (1997).
- Patterson, Gibson and Katz, RAID (1988); Corbett et al., Row-Diagonal Parity (FAST 2004).
- Weatherspoon and Kubiatowicz, Erasure Coding vs. Replication (IPTPS 2002).
- Dimakis et al., Network Coding for Distributed Storage Systems (IEEE Trans. IT 2010): repair bandwidth.
- Huang et al., Erasure Coding in Windows Azure Storage (USENIX ATC 2012): local reconstruction codes.
- Sathiamoorthy et al., XORing Elephants (VLDB 2013); Rashmi et al., Hitchhiker (SIGCOMM 2014).
- Muralidhar et al., f4: Facebook's Warm BLOB Storage (OSDI 2014): replication for hot data, coding for warm.
- Silberstein et al., Lazy Means Smart (SYSTOR 2014): deferred repair.
- Ford et al., Availability in Globally Distributed Storage Systems (OSDI 2010): correlated failures dominate.
- Cidon et al., Copysets (USENIX ATC 2013): placement decides loss frequency.
- Schroeder and Gibson, Disk Failures in the Real World (FAST 2007); Bairavasundaram et al., latent sector errors (SIGMETRICS 2007) and data corruption in the storage stack (FAST 2008).
- Greenan, Plank and Wylie, Mean Time to Meaningless (HotStorage 2010): why this audit reports loss probabilities and bytes, not MTTDL.
- Quinlan and Dorward, Venti (FAST 2002): content-addressed archival storage.
- ZFS RAID-Z: variable-width stripes without padding, the model for `stream-*` layouts here.

## Frozen experiments and outcome

Frozen at `06b785271` before any held-out data existed (`FROZEN.md`). Held-out: ho-redis and ho-curl
(real first-parent histories, 30 versions each) and ho-syn (SYNTHETIC, seed 2, 2.1 GB, 347 packs).

| | Hypothesis | Bar | Result | Verdict |
|---|---|---|---|---|
| H1 | patch 01 repairs every single-pack loss | 100% | real stores 27/27 (pin 0/27); ho-syn sample 33/33 (pin 27/33, failing on all 6 packs with manifests) | PASS |
| H2 | incumbent repair is bound by full scans | scans ≥ 60% of wall; 0→10 ms delay < +25% | scans ≈100% (0.98 to 1.12 of wall); +3% | PASS |
| H3 | targeted repair ≤ 0.5x wall and CPU, TTFR ≤ 0.5x, full-verify variant < 1x, outside A/A noise | all, every cell | medians: wall 0.05 to 0.12x, CPU 0.03 to 0.07x, TTFR 0.07 to 0.29x, full-verify variant 0.80 to 0.90x (one repeat 1.13x); A/A spread 0.84 to 1.23x; 4 of 4 cells | PASS |
| H4 | `sizeaware-rs2` beats best replication by ≥ 0.2 (single, two-pack loss) at 25% | every store with largest pack ≤ 25% | ho-syn: gap 0.72 and 0.93; ho-redis 0.00 and 0.00; ho-curl -0.06 and -0.01 | **FAIL** |
| H5 | model predicts physical repair exactly | every case | 54 of 54 (49 rebuilt byte for byte and verified, 5 correctly called unrecoverable) | PASS |
| H6 | pack-keyed eager coding ≥ 3x replication I/O; chunk-keyed lazy ≥ 40% cheaper | both real histories | 7.6x and 7.9x; 62% and 71% cheaper | PASS |
| H7 | second domain cuts losses ≥ 10x more than best local at 50% (modelled) | every store and risk set | 280x to 1350x (or all losses) vs 2.0x to 4.4x | PASS (modelled) |
| H8 | RS(8,2) encodes ≥ 0.5 GB/s on one core | 5 runs | 1.09 to 1.16 GB/s | PASS |

Post-hoc (not a frozen pass): `stream-rs2` at 25% meets the H4 bar on all three stores (single-pack gap
0.50 to 0.72, two-pack gap 0.40 to 0.93).

### Deviations from the frozen plan

- **H1 on ho-syn ran on a sample.** The frozen plan said every pack of every held-out store. Each ho-syn case
  copies 2.1 GB twice and runs three full deep scans, about 2 minutes per pack under load, so all 347 packs
  would have taken over 10 hours. ho-syn ran on the first 3 packs in name order plus 30 packs drawn with seed
  101 (`scored/syn-sample-packs.txt` in `raw/scored/`). Both real stores ran in full.
- **The first physical batch was lost to a script error** (a Python literal), before any result was read.
  It was rerun unchanged.
- **The sweep script skips the second deep verify when a reference engine's repair has already failed**
  (`pin_deep_verify_ok: null`). This saves time and changes no verdict: the bar applies to the patched engine,
  which is always verified.

## Measured versus modelled

| Claim | Kind | Evidence |
|---|---|---|
| Lost inline manifests make peer repair fail; patch 01 fixes it | measured | CLI sweeps on 4 dev and 3 held-out stores, pin and head, deep verify by the unpatched binary |
| Repair time, CPU, bytes, time to first read, foreground latency | measured | `raw/scored/repair-ho-syn.jsonl`, 78 runs; a separate peer process behind a delay proxy on one host |
| Coding schemes rebuild real packs | measured | `f37sim phys`: real pack bytes encoded, packs deleted from a disposable copy, rebuilt, compared byte for byte, deep-verified by the pin binary |
| Encode throughput | measured | Go benchmark, 5 runs, one core |
| Loss probability per failure class | modelled on real layouts | `f37sim fail`: real pack sizes, record offsets and root closures; the failures are injected in the model; the evaluator matches physical decode in 300 random trials and in every `phys` case |
| Lifecycle I/O under churn | modelled on real histories | `f37sim life`: the real sequence of pack writes and retirements; I/O is counted, not timed |
| Annual loss under risk rates | modelled with assumed rates | `f37sim mc`: rates are assumptions (FROZEN.md, `failures.go`), not field data |
| Second independent domain | modelled; physical claim evidence-blocked | no second host, site or account exists in this lab, and no billable resource was created |

## Results

### 1. Lost manifests (patch 01)

Where the manifests live decides what a lost pack takes with it. On the real stores, every pack held some
inline manifest records (19 or more per pack), because small manifests are packed with the data they name. Losing any one pack
therefore made objects unreadable whose chunks were all still present elsewhere, and the repair scan could
not say which chunks those objects needed.

| Store | Packs lost (one at a time) | Pin repair | Patched repair | Unpatched deep verify after patched repair |
|---|---|---|---|---|
| dev st-sq | 13 | 0 pass (all fail) | 13 pass | pass |
| dev st-jq | 7 | 0 | 7 | pass |
| ho-redis | 11 | 0 | 11 | pass |
| ho-curl | 16 | 0 | 16 | pass |
| ho-syn (33 of 347) | 33 | 27 (fails on all 6 packs holding manifests) | 33 | pass |
| ho-redis at head 398d6efaf | 11 | 0 | 11 (patch applies cleanly) | pass (head binary) |

A typical case (dev st-sq): 750 manifests unreadable, 750 repaired, then 868 chunks found and repaired on the
rescan, post-repair deep verify passes. The repaired store is also readable by the unpatched engine, because
the patch only writes the manifest files that the read path already falls back to.

The patch changes three things. The reachability scan records each live manifest it could not use and the
digest its roots record. Peer repair fetches those first, by digest, with the existing transfer workers;
`fetchRepairChunk` already re-hashes what the peer sends, and the patch checks again before publishing. Then
it rescans, so the chunks those manifests name become findings. A peer that lacks a manifest leaves it
reported as a failure, and nothing is published for it. Tests: a loss of every pack (manifests and chunks),
an empty peer (honest failure, nothing written), a peer returning wrong bytes (refused), and a second repair
that finds nothing to do. The repository's 215 tests matching repair, scrub, verify or sync pass with the
patch, and so does a focused race run (`raw/scored/qualification.txt`). The patch also covers a lost `manifests/<uuid>.json` file through the same
path; that case is exercised only by code review, not by a dedicated test (thin spot).

### 2. Where repair time goes

ho-syn (SYNTHETIC, 2.1 GB, 347 packs, 7185 roots), patched engine, separate peer process, 3 paired repeats
per cell, medians:

| Damage, delay | Arm | Wall | CPU | First damaged object readable | Peer bytes |
|---|---|---|---|---|---|
| 4 packs lost, 1 ms | incumbent | 5.52 s | 18.6 s | 1.43 s | 14.6 MB |
| | incumbent (A/A copy) | 5.83 s | 19.5 s | 1.45 s | 14.6 MB |
| | targeted | 0.30 s | 0.61 s | 0.15 s | 14.6 MB |
| | targeted, demand-first | 0.43 s | 0.79 s | 0.10 s | 14.6 MB |
| | targeted + full deep verify | 4.44 s | 14.3 s | 0.11 s | 14.6 MB |
| 4 packs lost, 10 ms | incumbent | 5.81 s | 19.5 s | 1.51 s | 14.6 MB |
| | targeted | 0.38 s | 0.77 s | 0.20 s | 14.6 MB |
| 20 records corrupt, 1 ms | incumbent | 5.89 s | 20.2 s | 1.45 s | 1.5 MB |
| | targeted | 0.67 s | 1.32 s | 0.43 s | 1.5 MB |
| | targeted + full deep verify | 4.89 s | 15.2 s | 0.37 s | 1.5 MB |
| 20 records corrupt, 10 ms | incumbent | 5.88 s | 20.0 s | 1.48 s | 1.5 MB |
| | targeted | 0.67 s | 1.24 s | 0.43 s | 1.5 MB |
| 4 packs lost, 0 ms | incumbent | 5.64 s | 19.1 s | 1.41 s | 14.6 MB |

The incumbent's deep findings scan (1.3 to 1.6 s, measured separately) and its post-repair deep verify (4.1
to 5.4 s) together equal its whole wall time. Transfer is 2 to 3 bulk requests. Repair is therefore bound by CPU spent hashing the whole
store, not by round trips, read amplification of the damaged data or the network. A tenfold higher delay
changed nothing that matters. Foreground reads of undamaged objects kept a p99 of 16 to 33 ms in every arm;
the targeted runs are too short to give that p99 many samples.

What the targeted prototype guarantees, precisely: every chunk any live root names is present (presence
scan, before and after); every record in the packs a scrub named is checked, and the live ones are fetched
and verified by digest; every chunk of every root that references a repaired digest is deep-read after
repair. It does not re-hash chunks it had no reason to suspect. Silent corruption elsewhere is left to the
next scrub. The `targeted + full deep verify` arm restores the incumbent's guarantee and is still faster
(0.80 to 0.90x), because it skips the first deep scan. The prototype stops and defers to the incumbent when a
named pack's own index is unreadable.

Demand-first ordering helped little (0.10 vs 0.15 s): almost all of the gain comes from not scanning first.

### 3. Protection at a matched space budget

Final inventory of each held-out store, budget 0.25 of pack bytes, 200 trials per class, probability that the
failure loses any root (current or historical):

| Store (packs, largest) | Scheme | Overhead | 1 pack | 2 packs | 64 sectors | pack metadata | same-second cohort |
|---|---|---|---|---|---|---|---|
| ho-redis (11, 19%) | best replication | 0.20 to 0.23 | 0.55 | 0.81 | 1.00 | 0.55 | 0.90 |
| | stream-rs2 | 0.25 | **0.00** | 0.41 | 0.36 | 0.00 | 0.69 |
| | stream-rs3 | 0.25 | **0.00** | 0.28 | 0.05 | 0.00 | 0.69 |
| | live-rs2 | 0.23 | **0.00** | 0.39 | 0.38 | 0.00 | 0.69 |
| ho-curl (16, 17%) | best replication | 0.22 to 0.26 | 0.50 | 0.78 | 1.00 | 0.50 | 0.54 |
| | stream-rs2 | 0.25 | **0.00** | 0.06 | 0.07 | 0.00 | 0.00 |
| | live-rs2 | 0.20 | **0.00** | 0.12 | 0.08 | 0.00 | 0.00 |
| ho-syn (347, 2%) | best replication | 0.25 | 0.72 | 0.93 | 1.00 | 0.72 | 0.70 |
| | stream-rs2 | 0.25 | **0.00** | **0.00** | 0.00 | 0.00 | 0.04 |
| | sizeaware-rs2 (frozen) | 0.25 | 0.00 | 0.00 | 0.00 | 0.00 | 0.04 |

Padding matters: coding fixed-size stripes over packs of different sizes (`pad-xor`) needs 0.47 to 0.60
overhead for the same single-pack protection, because it pads 0.86 to 1.39 of the pack bytes with zeros.
Laying packs end to end in the stripe (`stream-*`, the RAID-Z idea) needs no padding. Coding inside each pack
(`intra-xor8`, the existing sidecar's idea) protects against sectors and metadata but not against losing the
pack.

The geometry bound behind H4's failure: an RS(k,m) stripe survives a lost pack only if the pack spans at most
m of its k columns. `sizeaware-rs2` decided per pack whether it fits one column and copied the ones that did
not; on stores whose largest packs are 17 to 19% of the bytes that spent the whole budget on copies. Letting a
pack span two columns, as `stream-rs2` does, removes the problem at no extra cost.

### 4. Physical check of the model

`f37sim phys`: parity encoded from the real pack files, 1 to 3 random packs deleted from a disposable copy,
rebuilt from the surviving packs and parity alone, compared byte for byte with the originals, installed only
if identical, then deep-verified by the unpatched pin binary. Seeds 101 to 103.

| Store | Layout | 1 pack lost | 2 packs lost | 3 packs lost | Encode whole store | Rebuild |
|---|---|---|---|---|---|---|
| ho-redis | stream-rs2 RS(8,2), 0.25 | 3/3 rebuilt | 3/3 | 2/3 (1 beyond tolerance) | ≤ 62 ms | ≤ 31 ms |
| | sizeaware-rs2 RS(5,2), 0.40 | 3/3 | 3/3 | 2/3 | ≤ 58 ms | ≤ 27 ms |
| ho-curl | stream-rs2 RS(8,2), 0.25 | 3/3 | 3/3 | 1/3 | ≤ 78 ms | ≤ 60 ms |
| | sizeaware-rs2 RS(4,2), 0.50 | 3/3 | 3/3 | 3/3 | ≤ 104 ms | ≤ 66 ms |
| ho-syn | stream-rs2 RS(8,2), 0.25 | 3/3 | 3/3 | 3/3 | 3.6 to 3.7 s | 0.44 to 1.75 s |
| | sizeaware-rs2 RS(4,2), 0.50 | 3/3 | 3/3 | 3/3 | 4.1 to 4.6 s | 0.40 to 0.65 s |

In all 54 cases the model's prediction matched: the 49 cases it called recoverable were rebuilt byte for byte
and passed the pin binary's deep verify; the 5 it called unrecoverable could not be rebuilt and failed it.
Rebuilding lost packs locally from parity took 0.4 to 1.7 s on the 2.1 GB store, with no peer at all.

The physical decoder reads whole shards (10 MB to rebuild a 17 KB pack on ho-redis), while the model counts
only the byte ranges that a decoder needs (84 KB). That is a property of the prototype, not of the code;
the measured read amplification here is an upper bound.

### 5. Lifecycle cost under churn (reconciled with F36)

I/O per final byte over the whole history, budget 0.25 for the coded policies:

| Policy | ho-redis | ho-curl | ho-syn (SYNTHETIC, low churn) |
|---|---|---|---|
| copy each pack (rep-pack) | 4.52 | 3.65 | 1.01 |
| copy each live chunk (rep-chunk) | 2.61 | 2.65 | 1.00 |
| RS(8,2) keyed to packs, re-encoded at once | 35.7 | 27.9 | 4.06 |
| RS(8,2) keyed to packs, rebuilt lazily | 18.1 (pins 3.5x dead) | 14.6 (2.7x) | 4.03 |
| RS(8,2) keyed to chunk records, re-encoded at once | 18.5 | 18.8 | 4.01 |
| RS(8,2) keyed to chunk records, rebuilt lazily | 10.4 (pins 1.6x dead) | 10.6 (1.7x) | 4.00 |
| copy while younger than 10 steps, then RS(8,2) by chunk record | 3.46 (redundancy 0.91) | 4.10 (0.80) | 4.58 (0.46) |

Real histories rewrite their packs 3.7 to 4.5 times over (dev: 2.8 to 6.2), because maintenance repacks as
versions retire. Parity tied to a pack is rewritten with it. Tied to chunk records it survives repacking but
still has to drop retired records. Lazy rebuilding saves I/O by keeping dead bytes that parity still depends
on. Copying young data and coding it once it is old is the only coded policy within reach of plain copies on
the real histories, but on them most bytes are still young after 10 steps, so it saves little space (it
keeps 0.80 to 0.91 redundancy).

This lines up with F36's finding that offloaded packs are old and rarely rewritten: the bucket tier is where
coding is cheap, and where F36's proof-freshness cost argues for checking parity instead of re-reading data.
On ho-syn, whose packs rarely change, every policy costs about 4 bytes of I/O per byte, mostly the initial
encode reading the data.

### 6. Fault domains (modelled)

Annual risk, `mid` set (assumed rates), 3000 simulated years, expected logical bytes lost per year:

| Store | none | best local, 0.25 | best local, 0.5 | second-domain copy (1.0) |
|---|---|---|---|---|
| ho-redis | 1.43 MB | 1.06 MB | 0.57 MB | 0.004 MB |
| ho-curl | 2.11 MB | 1.20 MB | 0.58 MB | 0.002 MB |
| ho-syn | 80.3 MB | 53.9 MB | 39.4 MB | 0 |

Coding at 0.25 makes small losses rare (on ho-syn the yearly chance of losing anything drops from 0.27 to
0.02), but expected bytes lost stay dominated by losing the whole local domain, which no local scheme
survives. The remote bucket is a domain for the packs offloaded to it, not a backup of the local ones, and a
DF38 bundle is a backup only if it is kept in another domain.

### 7. Encoding cost

Pure Go table lookup, one core, 5 runs: XOR(8) 3.3 to 4.3 GB/s, RS(8,2) 1.09 to 1.16 GB/s, RS(10,4) 0.51 to
0.56 GB/s, LRC(12,2,2) 0.86 to 0.95 GB/s. For comparison, SHA-256, which ZeroS3 already computes for every byte written
and which F35 found to be most of write-path CPU, runs at 1.38 to 1.40 GB/s on the same core (3 runs). RS(8,2)
encoding at seal time would cost about as much CPU again as the hashing; it would not be a bottleneck by
itself, but it is not free. Planning a layout takes about 2 ms or less for 347 packs.

## Guarantees, stated precisely

- **Patch 01:** after `repair -from PEER` succeeds, every live manifest that was missing or did not hash to
  its recorded digest has been replaced by bytes from the peer that do, and the incumbent's full deep verify
  has passed. If the peer lacks a manifest, repair reports it and the store stays as it was for that object.
- **Targeted repair (prototype):** see section 2. Equivalent to the incumbent only with the full verify arm.
- **Coded layouts (model and physical prototype):** a layout tolerates a loss exactly when, in every stripe,
  the lost shard ranges at each offset are recoverable by the code's plan at that offset; the evaluator
  computes this and the physical decoder confirms it byte for byte. Parity in the same domain as the data
  protects nothing against that domain's loss.

## Cost model

Space: parity bytes over pack bytes (`overhead` in every row), plus padding where a scheme pads. Lifecycle:
bytes written and read to keep protection current as packs are written and retired (section 5). Repair:
wall, CPU and bytes fetched (section 2). Annual loss: expected bytes and probability of any loss per year
under stated risk rates (section 6). Dollar cost is left to F36's price model: at F36's prices, parity bytes
cost the same per GB as data bytes, so space overhead converts one to one.

## Patch status

| Patch | What | Tested | Recommendation |
|---|---|---|---|
| `patches/01-repair-lost-manifests.patch` | peer repair fetches unusable manifests by digest, then rescans | new tests (3), repair/scrub/verify/sync tests, focused race run, CLI sweeps at pin and head | adopt: correctness fix, small, no format change, output readable by unpatched engines |

The targeted repair prototype (`code/zeros3_f37rep_test.go`, `f37ScopedRepair`) and the coding package
(`code/protect`) are research code, not patches: they need an engine design (where hints come from, how
parity files are named and fenced) before they can become one. IDEAS.md lists that work.

## Limitations and thin spots

- **One host.** Peer and victim share a machine and disk; the delay proxy models distance, not bandwidth or
  a separate failure domain. Absolute times would differ on real hardware; the ratios rest on CPU work that
  does not depend on the network.
- **ho-syn is synthetic.** The large-store timing (H2, H3) and the small-pack protection result rest on it.
  The real held-out stores are small (12.5 and 30 MB), so the real-workload timing evidence is the dev st-sq
  runs (33 MB): targeted 0.23 to 0.65 s vs incumbent 0.63 to 1.01 s (2 lost packs, 3 repeats, before the freeze).
- **Three repeats per timing cell.** The A/A spread was 0.84 to 1.23x; the measured gaps are 8 to 20 times
  larger, but tail latency under load was not studied.
- **Targeted repair needs to know where the damage is.** Lost packs show up in a presence scan; corruption
  needs a scrub report or a read error. The lab passed the damaged pack paths as that report.
- **The risk rates are assumptions.** Section 6 shows the shape of the answer, not field probabilities.
- **No second domain exists here.** Every cross-domain claim is modelled; the physical claim is
  evidence-blocked.
- **The lifecycle model counts I/O, not time,** and assumes parity is maintained per stripe of 8 data packs.
- **H4 failed as frozen;** the `stream-rs2` result that meets its bar is post-hoc.
- **The physical decoder reads whole shards,** so its read figures are an upper bound.
- **A lost `manifests/<uuid>.json` file** goes through the same patched path but has no dedicated test.
- **H1 on ho-syn is a sample** of 33 of 347 packs.
- **Pack composition at head differs** (DF101 online packing). The manifest result was rechecked at head; the
  timing and model results were not.

## Reproduction

All tools live under `code/`. Builds use the pin worktree with the lab files copied in and the build tag
`f37lab`; the patched engine is the pin plus `patches/01`.

1. Histories: `REF=... code/gen_hist.py <repo> <out> 30 tests/[,deps/]`.
2. Stores and inventories: `F37_CFG='{...}' go test -tags f37lab -run TestF37Build` (configs in this README and FROZEN.md).
3. Repair timing: `F37_REP='{...}' go test -tags f37lab -run TestF37Repair`, scored by `code/scripts/score_repair.py`.
4. Models: `code/protect/cmd/f37sim static|fail|mc|life|phys`, scored by `code/scripts/score_models.py`.
5. Manifest repair sweeps: `code/scripts/cli_pack_sweep.sh STORE WORK OUT LABEL PIN_BIN PATCHED_BIN`.

Raw rows: `raw/dev/` (before the freeze, never scored) and `raw/scored/` (held-out).
