# DF16 architecture audit: where compression context exists today

Engine at `f900e86` (DF15 close, identical to DF14's engine). Line numbers
refer to that tree.

## Contexts that exist

| Context | Where | Encoder sees | Decoder rebuilds from | Identified by | Lifetime |
| --- | --- | --- | --- | --- | --- |
| Record stream | `packCompressor.encodeIndependent` | the record only | the record | — | the record |
| Pack preset | `encodePreset`, `choosePackPreset`, `stagePackDict` | 128 B samples of up to `packDictRecords` records of the pack being staged | the pack's dictionary record (written first and, with `ZSPD` prefix, last) | SHA-256 of the dictionary, cited per record | the pack; rebuilt by `packDictionaryRepair` from the surviving copy |
| Blocked record | `encodeBlocked` | the record's blocks primed with the pack dictionary | the pack dictionary + block | `packblk` feature | the pack |
| XD frame program | `xdEncodeOpsSum` | one frame's program (≤128 KiB of target by default) | the frame payload | — | the envelope |
| XD COPY | `xdOp{base>=0}` | every verified base (≤4) | the base body (`authDeltaBody.bases[i].ReadAt`) | base SHA-256 + size in the envelope header and record | until the dependent body is retired (GC roots) |
| ZW1/ZW2 windowed | `dwDcoreWEncode` | one base, 1 MiB windows, ZW2 restart segments | base pages | `zw2` feature | the record |

Answers to the seven audit questions:

1. **Which contexts exist.** Per-record DEFLATE history, a per-pack stored
   preset dictionary, and XD COPY references. No frame program ever sees
   base bytes as DEFLATE history; literals compress only against earlier
   literals and op headers of the same frame.
2. **Availability during encoding.** `bestDelta`, `rgGraph.memOpts` and
   `rgGraph.encodeFor` hold every candidate base in memory (`xdSrc.data`)
   when they serialize ops, so base-derived context is free to read at
   encode time.
3. **Reconstruction during decoding.** `authDeltaBody` already opens every
   declared base (`c.body`, depth-checked) before the first frame is
   read; `ReadAt` on a base body is bounded and verified. A dictionary
   drawn from declared bases needs no new dependency resolution.
4. **Identification.** Pack dictionaries are named by digest and stored
   twice. XD bases are named by content SHA-256 and size, so any byte
   range of a base is a stable, representation-independent identifier:
   re-encoding a base (CDC → delta → rep) does not change its bytes.
5. **Retention.** Bases are retained exactly while a dependent body names
   them (`rec.Bases`; `authCheckClosure`; GC marking). Pack dictionaries
   live and die with their pack.
6. **Random-access work.** A point read parses the envelope header,
   inflates one frame program (mean 1–109 KiB by family at 128 KiB spans,
   `raw/combined.log.gz` `native_mean_inflate`) and executes the copies
   of the requested range against the bases.
7. **Generalizing without a new format.** Not possible for XD frames: the
   frame mode byte is validated `mode <= 1` (`xdParseHeader`), so a primed
   frame needs a new mode, and the pack preset machinery runs below the
   authority layer on opaque records (XD payloads are already DEFLATE and
   stay raw in packs). DF16 therefore adds an explicitly versioned
   envelope (version 2) whose old readers fail closed.

## Delta dependency construction and proof

`bestDelta` and `memOpts` encode each candidate base set; only bases a
COPY uses enter the header (`refs`, first-use order). The record copies
the header's base list (`rec.Bases`); `newDelta` rejects a mismatch, a
depth below the bases' depth+1, and any envelope whose size, digest or
total length disagree with the record. Publication runs
`authCheckClosure`, raises store features (`authRecordFeatures`) and only
then writes the record; proofs reconstruct through the same reader.

## DF15 framing patch

`framing.patch` adds `xdEncodeOpsFramed` (program budget) and
`AuthPolicy.FrameProgram`; it is not present in the engine (`git apply
--check` succeeds on `f900e86`). DF16 implements the same rule natively as
`FrameProgram`; `raw/framing-equivalence.txt` shows identical envelope
digests from the patched DF15 engine and DF16 for 12 span/budget pairs on
MDN, M4 tar and BusyBox.

## Planner read model

`rgGraph.layoutDelta` decodes every frame of a delta option to collect
COPY spans, and `touch` charges base reads proportionally to the
requested range. A primed frame's dictionary costs the same base bytes
whatever part of the frame is read; DF16 records those ranges per frame
(`rgOpt.dicts`) and charges them on every touch of the frame, expanding
each distinct range once per traversal (`rgTouch.dicts`). Without that
memo the exhaustive optimizer, which also scores cyclic assignments to
depth 5, fanned out multiplicatively (observed: >15 min on a 3-object
family, against 15 s with the memo).
