# DF141: pack protection sets and exact recovery

Adopts F47's per-pack Reed-Solomon sets on the current tree as `zeros3 protect` (engine section 16j, opt-in), with a new geometry, encoder,
ownership fence and lifecycle. Pin `8c8941471`; candidate engine blob and test receipts: `raw/tests.txt`. Plan fixed before held-out data: `FROZEN.md`.

**Recovery class.** A covered pack comes back byte for byte, published only after the full pack verification against its id. Local (default,
parity beside the store): any 2 columns in every row of 16 KiB slices, so any run up to 1008 KiB, and any damage to a pack below about
1.5 MiB; not the loss of the device. Domains (`-domain DIR`, repeated): loss of every pack file and of any m domains.
**Not covered:** journal, snapshots, manifest files, loose chunks, active segment, authority logs, remote bodies. `protect status` lists them in bytes;
they need a managed backup or a peer. A domain's independence is the operator's statement: the engine refuses too few domains, one named twice, and shared
devices (unless allowed), and cannot see a shared host. Everything here ran on directories of one disk: mechanism, not availability.

**What changed against F47**
- Size-aware k: the cheapest of 1..min(16, max(2, size / 512 KiB)), m = 2, page-aligned columns, 16 KiB slices. F47's fixed 8+1, 8+2 and 4+2 lose
  whole 1 MiB runs on small packs (held-out `raw/geometry_heldout.md`; dev `raw/geometry_dev.md`, where the choice was made).
- Encoder: XOR and word doublings, one read, body proof instead of record decoding. 5.7x less CPU than F47's on Postgres history and 2.7x less on
  synthetic data (`raw/encode_ab_f47.jsonl`, interleaved, set shapes differ: 8+2/64 KiB against the adaptive one).
- Rooted and legacy pack ids; raw, static, numeric, packref1 and packref2 records (TestDF141CurrentPacks). An owner token and the inode of
  PROTECT.json fence copied stores. The set of a pack lost under a running server is kept. `check` and `status` run beside a server.

**Held-out results** (redis tags; F47's synthetic family seed 2; synthetic numeric/CSV/JSON/log data; `raw/trials.jsonl`)
| | result | bar |
|---|---|---|
| real trials ending as the exact model predicts | 78 of 78 | all: met |
| damage repaired: new / ZSPAR1 / peer | 24 of 24 / 9 of 24 / 12 of 12 | |
| model, 400 seeds: new at least ZSPAR1 | 21 of 21 cells (sec32: 0.32, 0.96, 1.00 against 0, 0, 0.03) | all: met |
| allocated / pack bytes: new, ZSPAR1 | 0.391, 0.655, 0.260 against 0.344, 0.582, 0.245 (1.06-1.14x) | at most 1.15x: met |
| all packs and m domains lost | 2+1, 2+2, 4+2, copies 1+0 and 1+1: 15 of 15 exact | all: met |
| allocated, 2+1 and 4+2 | 1.51 and 1.51-1.52; copies of equal guarantee 2.01 and about 3 | within 5% of (k+m)/k: met |
| encode, MB of packs per CPU second | 333 on syn2; **143 and 148 on the 6 and 12 MB stores** | 250 met; 200 **missed**: a sync takes 0.04-0.08 s, mostly process start |
| no configuration, build CPU against the pin | syn2 inside the A/A spread; redis +3% and series +4% in three unbalanced rounds, so repeated afterwards on series as six ABBA blocks: -0.5% +- 1.7% (s.e.; `raw/life_abba.jsonl`) | within A/A: met only in the repeat |
2+2 costs 2.01, no less than two copies, but survives any two losses instead of one.

**Costs.** Keeping sets during ingest and maintenance (`raw/life.jsonl`, 3 rounds): 0.1 s of 30 CPU s on redis, 1.9 of 82 on syn2; writes +13% and +22% (domains 2+1:
+35% and +90%). Repair including its deep verify: 0.3-0.4 s on small stores and 3.2 s on 742 MB, against 1.8-2.0 and 4.0 s for the peer procedure; for the loss
of every pack of syn2 the two tie at 8 s (loopback peer). ZSPAR1 install is faster (0.02-0.4 s) but was told which packs to repair. Helper reads: 0.6-18 MB per
damage. Encoder memory 33 MB (local), 72 MB (domains); `rss_mb` of 726 in `raw/trials.jsonl` is the harness parent's, not the engine's. Beside an unpaced 742 MB sync
GET p99 goes from 1.1-1.3 to 1.6 ms, PUT p99 from 2.6-12 to 6-11 ms; paced at 25% both stay in the idle range (`raw/foreground.jsonl`).

**Decisions.** *Two stages stay*: encoding at publication would save the second read and proof hash, about 35% of a sync (`raw/encode_profile.txt`), under 1% of build CPU, and would
put encoding on the commit path; new packs are uncovered until the next pass. *Opt-in*: 26-65% more space is the operator's choice; unconfigured stores pay one `stat` a pass.
*ZSPAR1* stays readable and unchanged. *Not built*: coded managed backup (hard-linked generations already share packs, and the metadata would still need whole copies),
repair on read, closure-grouped placement (F47's negative result).

**Measured negatives.** 256 KiB columns take 35-46% less space but lose 1 MiB runs (repaired: 0-0.64 against 0.99-1.00). 64 KiB slices save 0.4% and lose scattered sectors (sec32 on series 0.60 against
0.96). m = 1 takes 33-49% less and repairs 0-0.59 of 1 MiB runs. Small stores still pay 39-65%: a pack below 1.5 MiB gets at most 2+2, the space of a copy.

**Limits.** `repair` needs the server stopped. A full domain disk stops encoding and still retires sets; only the store's own floor is tested. Domains removed from the list keep their old files.
Set files are proven when used or by `check`, not by maintenance.

**Handoff to DF143**
- Persistent: `PROTECT.json` (version 1), `protect/`, `<domain>/zeros3-protect/{DOMAIN,<set>/OWNER,<set>/tmp}`, `*.zps` magic `ZSPSET1`. **No FORMAT.json feature**: no reader needs the sets.
- Shared code touched: `MaintReport.Protect` and the `maintProtect` call at the end of `maintainOnline`; `backupSkip` and `authorityMemoKey` skip `protect/`; `case "protect"` in `main`. The pack
  writer and reader are used, not changed (`readPackLayout`, `newPackBodyProof`, `verifyPackFile`, `publishCheckedPack`, `listPackInventory`, `spaceGate.spare`).
  A peer that changes pack identity or `newPackBodyProof` must rerun TestDF141CurrentPacks.
- To regenerate on the combined tree: the source map row for 16j and `rgProducerSource`/`rgProducerSums` (TestDF45 producer tests fail until then; not run here).
- Docs: OPERATIONS "Pack protection sets", STATUS row "Pack protection set".
