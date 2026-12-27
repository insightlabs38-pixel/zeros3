# DF225: state of a stream, kept in generations

Contributor slot 2 of DF224-DF227; DF227 integrates and runs the gates. Pin research/next a2580d87 (DF220-DF223). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, in-process server on loopback. Read: the current source (16zh streams, 12a live graph; 16zm catalogs
and 16zi2 checkpoint groups by their headers), DF177/DF204 reports, differential dataflow (CIDR 2013, traces and compaction), Nexus' abstract (FAST27,
stateful functions at tiering). Kafka Streams' concepts page only redirected here; its KTable, tombstone and grace rules are used as known.

## Supplementary: the live graph's audit (DF204)
- **Cause:** an explicit pass lists snapshots for its full scan, then `graphMark` listed them again. A capture's snapshot published in
  between was counted by the graph only, so the audit saw "extra manifests" or "extra chunks" and dropped a correct graph.
- **Fix:** the mark keeps the scan's snapshot cut (`maintMark.snaps`); the graph of that pass counts those, defers newer ones to the next
  mark, keeps removed ones counted until then, and calls the audit inconclusive where the scan read a snapshot it could not. TestDF204Readers:
  2-3 drops in each 1.5 s run on the pin, 0 in 5 runs and in both lanes after (raw/graph.txt). TestDF225GraphAuditSnapshotCut fails on the pin.

## What was built (zeros3.go 16zh2, `zeros3 stream state`; no store format, route or feature)
A state is a function of an exact prefix of a DF177 stream, kept beside it as ordinary objects by its client:
- **Kinds:** `latest` per key (last in the stream, or `-order time`; deletes win the same way and are kept), and tumbling `window`s of event
  time per key with records, numeric values and an exact decimal sum, least and greatest. With `-lateness` late records are counted in their
  window, not dropped. `-id`: a record whose id came before, anywhere in the prefix, is a counted duplicate. Every value names its record's offset.
- **Generations:** a build reads only the suffix since the last one (`StreamQuery.After`, verified blocks), writes one run of what changed,
  and merges runs within a factor of two in size. A generation keeps its end, the SHA-256 of every byte read (the hash state goes on to the next
  build), counts and watermark; `get -generation`, `retain -keep`, `verify` (rebuilds from the stream and compares every entry). If retention
  dropped bytes a state has not read, `build` refuses; `-skip-gap` counts them.
- **Runs:** sorted entries in 8 KiB blocks, an index of first keys and block digests, and a set of ids apart from it; named by the generation that
  wrote them and their SHA-256, so retention deletes runs of dropped generations and of builds that lost a race, never a kept one.
- **Compared, not taken:** full replay per query (the lab's third arm); the stream's index alone (second arm: exact for a key that is its series or
  a window by time, not with lateness or ids from elsewhere); a map with shared nodes as DF182's catalogs (needs a server route for a client-side stream;
  runs share whole runs instead, and retention of generations, not overlay, frees what they replace).
- **Faster parsing:** `streamJSON` now checks a line once and scans for names instead of decoding maps (exact: fuzzed against the old code).

## Lab (raw/lab.txt; every arm's entries equal; dumps equal a Python oracle, code/oracle.py)
Real: 20 916 file changes of this repository's history, 3.8 MB, 1 895 repeated ids, times out of order. Synthetic: 10^6 records, 79.7 MB, Zipf keys,
5% late, 3% repeated. Medians, 2 runs x 5 rounds, arms rotated:

| | state (get) | stream's index, reduced | full replay |
|---|---|---|---|
| 50 keys, real | **8.4 ms, 0.40 MB** | 25 ms, 2.2 MB | 109 ms, 3.8 MB |
| windows of a week, real | **2.8 ms, 0.05 MB** | 15 ms, 0.63 MB | 104 ms, 3.8 MB |
| 50 keys, synthetic | **16 ms, 0.77 MB** | 303 ms, 22 MB | 3 959 ms, 81 MB |
| windows of 10 min, synthetic | **3.3 ms, 0.10 MB** | 680 ms, 15 MB | 4 502 ms, 81 MB |

- **Snapshot plus suffix vs replay:** the last of 10 builds (8 MB suffix) 0.54 s (latest) and 0.46 s (window); a rebuild of the whole prefix 4.2 and 4.8 s.
- **What changed it, interleaved A/B, same answers:** the JSON scan halved rebuilds (7.7 to 4.4 s, 9.9 to 5.0 s) and the stream's own selections
  (keys 907 to 310 ms, windows 1 625 to 674 ms). The id set apart from the index: 50 lookups 3.3 MB, 56 ms to 1.9 MB, 19 ms; 8 KiB blocks to 0.77 MB.
- **Costs, measured negatives:** 10 builds wrote 4.0 times the final state (70.6 MB for 17.8 MB). Ids are most of a state (both states hold 0.97 M);
  8 KiB blocks cost 0.4-0.8% more state and read 20% more for the synthetic window range. A build holds 8 MB of parsed suffix (188 MB allocated).

## Proof
Every generation against an independent reference written from the definitions (TestDF225StateExact, Edges: by key, by window, history, compaction,
verify); appends beside builds, two builders at once, a server restart, stream retention inside and past a state, generation retention (Lifecycle);
13 of 13 planted defects caught (raw/defects.txt; two only after Edges was written); fuzz of runs, sets, entries, catalogs and the JSON scan.

## Limits
- Client-side and one builder at a time (a second gets a conflict). Not a stream processor: two kinds, JSON fields or one pattern, no user code.
- "Once" is only for duplicates by id within the prefix; deletes and ids are kept for ever. A state does not pin its stream (DF226's ground).
- Merges read whole runs into memory; states of many GB were not tried. `stream append`'s gain from the scan was not measured. One host, loopback.

## For DF227
- **Taken:** section 16zh2; `zeros3 stream state`; objects `STREAM/state/NAME/catalog` and `run/<gen>-<sha>` (ZEROS3_PROTOCOL, "State of a stream");
  `StreamQuery.After`; `streamJSON`'s scan (`streamJSONIn`, `streamMember`; `streamJSONSlow` is the old code); `maintMark.snaps`; test hook "graph audit".
- **Go:** `newStreamStateClient(*streamClient, name)`, `build(ctx, StreamStateBuild)`, `query(ctx, StateQuery)`, `verify`, `retain`, `status`;
  `newStateApplier` turns lines into entries (a consumer of DF224's feed or DF226's progress can feed it). srcmap.py has the row.
- Not regenerated: source map lines, producer sums (TestDF45ProducerIdentity fails until then), test costs (raw/tests.txt). **No gate was run**, by assignment.
