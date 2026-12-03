import json
H=['id','severity','class','title','source_sha','hypothesis','preconditions','evidence_path','impact','confidence','status','next_step']
F=[
['F16-001','MEDIUM','LOST_OPTIMIZATION','Small-object stores pay ~850 B of structural metadata per object version','89cf2f4',
 'H1/H2: per-object metadata, not payload coding, is the largest avoidable cost in small-object stores; one row per version needs <=150 B',
 'collections of small objects (package trees, JSON collections); engine v1 or binary lane after gc + repack-compress + compact + gc',
 'raw/cost-dev.jsonl, raw/holdout/cost.jsonl, raw/ot-small.jsonl, raw/holdout/ot.jsonl, raw/holdout/holdout_eval.json',
 'manifest object 293-295 B + two pack record headers/index entries 179-193 B + JSON journal record 369-401 B per object (npmA 845, H-npm 852, H-json2 875 B; binary lane 686-695 B) = 32-48% of the store; OT-1 at identical payload bytes stores 104-124 B/object: hot DEFLATE -28% jsonA, -32% npmA, -41.6% H-npm, -20.2% H-json2 (C2 PASS on H-npm and H-json2, FAIL on the 2-object bundle H-json, -2.3%)',
 'CONFIRMED','OPEN','stage 0 compatible step (DECISIONS.md section 6, F16-I011) or stage 1-2 object table'],
['F16-002','MEDIUM','LOST_OPTIMIZATION','Production cold tier leaves small-object metadata and small-record coding largely as hot','89cf2f4',
 'C1: an object table with per-object LZRC and a run dictionary allocates >=20% less than the engine cold tier at GET p50 <=1.5x',
 'small-object collections moved by tier rebalance (LZRC, 32 KiB pack dictionary)',
 'raw/holdout/engine_cold.txt, raw/holdout/engine_cold_read.jsonl, raw/holdout/ot.jsonl, raw/engine_cold.txt, raw/post/ot.jsonl',
 'H-npm cold v1 26,054,656 (chunk packs 15.01 MB, manifests 5.18 MB, journal 5.83 MB) vs OT-1 12,877,824 (-50.6%; -45.7% vs cold binary lane), GET p50 15.2 vs 16.3 us; with OT-1 history kept as well (post-holdout run, same configuration) 13,819,904 (-47.0% / -41.7%); H-json2 -24.9% / -20.8% at 0.98x (history kept: -22.8% / -18.5%); dev jsonA/npmA -40%. About 10 MB of the H-npm gap is metadata; ~3.7 MB is chunk coding (cold chunk payload ~13.6 MB est. vs 11.26 MB with a dictionary sampled over all small records, consistent with F15-001)',
 'CONFIRMED','OPEN','F15-001 patch for the coding part; F16-I011/I012 or object table for the metadata part'],
['F16-003','MEDIUM','LOST_OPTIMIZATION','Fully resident namespace: open time and heap grow per object','89cf2f4',
 'H3: a block index + bloom filter needs <=1/5 of the engine open heap per object at 2x10^5 objects',
 'synthetic 200,000 x ~1 KB objects, one bucket',
 'raw/cost-scale.jsonl, raw/ot-scale.jsonl, raw/post/ot.jsonl',
 'engine open 401 ms, heap 70.5 MB (352 B/object); OT-1 16 KiB blocks open 2.2 ms, 3.0 MB (15 B/object) at GET p50 98 vs 23 us; per-object index variant 33 MB (166 B/object, H3 fails for it); OT-1b direct records (post-holdout) open 0.8-2.2 ms, 1.0 MB (4.9-5.2 B/object) at GET p50 20-34 us (unchanged vs per-object index) and 83.1 MB (LZRC + run dictionary) vs engine 299.3 MB',
 'CONFIRMED (synthetic scale)','OPEN','namespace checkpoint as an authenticated sorted run (F16-I018), measure at 10^6'],
['F16-004','MEDIUM','LOST_OPTIMIZATION','Visibility journal keeps raw JSON per mutation forever: half of a pruned churned store','89cf2f4',
 'history retention is semantic; its encoding (369-524 B raw JSON per mutation, never sealed or compacted) is representation',
 'any store with overwrites/deletes; maintenance with prune to the newest version',
 'raw/churn.jsonl, raw/churn-engine-breakdown.txt, raw/post/churn.jsonl, raw/post/ot.jsonl (keeplog)',
 'churn 20K (overwrite 1/2, delete 1/4) then prune + gc + repack + compact: engine 35.4 MB of which journal 18.3 MB (52%, 524 B per mutation) for 15.07 MB live logical; OT-1 8.9 MB without history and 10.8 MB with a body-free DEFLATE history archive (55 B per churn mutation; 61-70 B per PUT on npmA, jsonA, H-npm, H-json2, 200K synthetic); OT-1b LZRC + dictionary with history 8.8 MB (-75%). Extends F15-I011',
 'CONFIRMED','OWNER_DECISION','seal checkpoint-covered journal prefixes into compressed segments (F16-I012); owner decides retention and audit-reader requirements'],
['F16-005','LOW','LOST_OPTIMIZATION','Small PUTs write ~10 KB of device pages per 1 KB object with one writer','89cf2f4',
 'H5: a WAL-first path writes <=0.6x the engine bytes per small PUT',
 'single writer, fsync per acknowledged PUT; 16 writers',
 'raw/churn.jsonl, raw/cost-scale.jsonl, raw/ot-scale.jsonl',
 'engine 10.2 KB per PUT (1 writer; 2.06 GB for 200K objects) and 3.7 KB (16 writers); OT-1 5.2 KB and 2.6 KB (0.51x, 0.70x); ingest wall at 16 writers 1.59 s engine vs 1.77 s OT-1: the engine already batches. H5 holds for one writer only',
 'CONFIRMED','OPEN','commit pipeline study (F16-I014); low priority'],
['F16-006','INFO','NEGATIVE_RESULT','Key-ordered value blocks lose on GET latency for small objects','89cf2f4 (prototype)',
 'H4: 64 KiB blocks save >=10% bytes over per-object coding with the same dictionary at <=3x GET p50',
 'frozen holdout H-npm, H-json2 (C4)',
 'raw/holdout/holdout_eval.json, raw/holdout/ot.jsonl, raw/ot-small.jsonl',
 'H-npm 16.5% smaller at 35x GET p50 (532 vs 15 us); H-json2 11.1% at 4.4x; 16 KiB blocks 10.8% at 8x on H-npm. H4 falsified on the holdout (dev showed the same direction)',
 'CONFIRMED','CLOSED','archive tier only (F15-I008), or a measured value cache (F16-I015)'],
['F16-007','INFO','NEGATIVE_RESULT','Large, versioned and incompressible objects gain nothing from the object table','89cf2f4 (prototype)',
 'H6: large/incompressible objects unchanged within 3% because metadata is <1% there',
 'ts-js (4 versions), rnd (4 MiB random), H-ver (4 versions of three.module.js), H-json (15.8 MB bundle)',
 'raw/ot-small.jsonl, raw/cost-dev.jsonl, raw/holdout/holdout_eval.json',
 'ts-js -0.3%, rnd -0.5%, H-ver -2.6% (C3 PASS), H-json -2.3% (hot DEFLATE); the engine delta lane (F15 def-archive) is far smaller on versions and OT-1 has no delta',
 'CONFIRMED','CLOSED','delta frames in a blob layer only if an object table is built (F16-I005)'],
['F16-008','INFO','PROTOTYPE_LIMITATION','OT-1 LIST and LZRC flush are slower than the engine','prototype',
 'implementation costs, not architecture',
 '200K synthetic objects',
 'raw/ot-scale.jsonl, raw/cost-scale.jsonl',
 'LIST 212-565 ms vs engine 106 ms (row decode and digest per meta block); LZRC at flush: put 134 s vs 47.8 s DEFLATE, compaction 97.6 s vs 8.8 s (that run overlapped a build; METHOD.md)',
 'CONFIRMED','OPEN','key-only LIST decode (F16-I017); recoding in compaction (F16-I004)'],
['F16-009','INFO','NEGATIVE_RESULT','A conventional B-tree table (SQLite) is not a dense small-object store','n/a (control)',
 'any table with one row per version removes the engine metadata cost',
 'SQLite 3.45.1, WAL, synchronous=FULL, one transaction per PUT, DEFLATE per object, VACUUM',
 'raw/post/sqlite.jsonl',
 'overhead beyond payload npmA 344, H-npm 318, jsonA 970, 200K synthetic 258 B/object (overflow pages), vs OT-1 104-124 and OT-1b 65-102; 200K synthetic store 180.4 MB vs OT-1b DEFLATE 144.0 MB; device writes 3.20 GB for 200K PUTs vs engine 2.06 GB and OT-1 1.19 GB; GET p50 10 us and LIST 128 ms are faster than both. The gain comes from the sorted immutable run layout, not from tables as such',
 'CONFIRMED','CLOSED','none'],
]
with open('FINDINGS.tsv','w') as f:
    f.write('\t'.join(H)+'\n')
    for r in F:
        assert len(r)==len(H), r[0]
        f.write('\t'.join(x.replace('\t',' ') for x in r)+'\n')
with open('FINDINGS.jsonl','w') as f:
    for r in F:
        f.write(json.dumps(dict(zip(H,r)))+'\n')
print(len(F))
