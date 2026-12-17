# DF50 design: cache lifecycle, precise invalidation, producer trust

## Phase A inventory (DF49 close a43758fb; what each cache keys on, and what removes it)
| cache | key / identity | trust domain | lifetime before DF50 | DF50 |
|---|---|---|---|---|
| manifest cache (`mcache`, 32 MiB) | manifest journal SHA-256 + UUID | verified bytes, re-read after 30 s | wholesale purge at prune, compact, repack, verify, repair | evicted by retirement of its digest; refused while retired |
| chunk cache (`ccache`, 32 MiB) | chunk SHA-256 | digest-checked copy, re-read after 30 s | same wholesale purge | tagged with the reading manifest; evicted when that manifest is retired or untagged |
| compiled XD programs (`xdprogs`, 16 MiB) | record piece-list identity + frame | derived from verified records; never re-read | same wholesale purge | tagged as chunks; generation fence on admission |
| pack descriptors (`fds`) | file path | physical handle | `unlinked` evicts condemned paths; wholesale purge | unchanged: wholesale at every purge point |
| replay tiers | epoch | opt-in | epoch bump | unchanged |
| plan cache (`plan-cache/`, 256 MiB disk) | SHA-256(params, kind, inputs); producer closure digest | analysis only; publication re-proves | complete-pass eviction; LRU under budget | trust gate added (D50-D2); lifecycle unchanged |
| live graph / mark memo (DF48/49) | content digests | in-process, rotation-audited | dropped on irregularity | unchanged |
| remote page/disk cache | remote object ranges | separate | separate trim | not touched |

Purge points: the online maintenance runner prunes history (`maintPruneHistory`) before every pass that has
versions to prune; each bucket's `ApplyHistoryPrune` was a wholesale purge. Online maintenance passes themselves
never purged serving caches; `compact`/`repack` are offline or archive-placement paths. With a retention policy
and any overwrite traffic, every pass therefore emptied the serving caches (dev: 16 purges in 16 cycles).

## D50-D1 precise serving-cache purge (zeros3.go "Precise serving-cache purge (DF50)")
- Retirement is exact: a namespace reference is removed only by `planHistoryRemoval` (overwrite/delete always
  archive). A pruned row's manifest digest is retired unless a kept row or the key's current root names it
  (restore re-references a retained row's manifest; a key's rows are its only possible references). An unreadable
  current root retires an unknown digest, which forces the wholesale purge.
- Tags: served reads pass the manifest digest to the chunk cache (`offerAs`) and to the authority context
  (`authOpenServed`, `ctx.tag`) for chunk and program inserts. Reads without a namespace root (snapshot,
  replica-internal, parsed manifests, research readers) are untagged.
- Purge point (`purgeServingCaches`, at prune, compaction and repack): evict manifests whose digest is retired,
  chunks/programs tagged with a retired digest, all untagged entries, all descriptors; bump the chunk epoch, the
  manifest shard generations and the program generation (inserts prepared before are refused); clear the chunk
  door and program admission history (fingerprints of content).
- Tombstone ring: the last 16384 retired digests (512 KiB at most, process memory) refuse later inserts tagged
  with them, so a read that resolved a root before the prune cannot reinsert after it. A prune retiring more
  than the ring holds, or an unknown digest, purges wholesale. Verify and repair keep the wholesale purge.
- Not changed: entries remain serving caches (no proof); 30 s revalidation of manifests and chunks; programs never
  re-read storage (as in DF42: a store that never prunes kept them indefinitely); verify -deep, proofs, repair
  and publication never consult these caches. Over-eviction of shared content is accepted (re-admitted by the
  next live read). No persistent state, no format change.

## D50-D2 producer-table source guard (D45-I5)
- Fact: the canonical build (`go build zeros3.go`, also validate.sh and DF45's variants) has no VCS stamp, so
  `vcs.modified` never fires. An edited producer built without regenerating `rgProducerSums` reused stale entries:
  `raw/phaseA/stale-incumbent*` (114 stale P hits; planned bytes 1209686 vs its cache-off 1209680).
- Mechanism: `//go:embed zeros3.go`; `rgSourceDigest` hashes the Go token stream (comments, layout, the generated
  blocks excluded); `rgProducerSource` (generated with the table by `ZEROS3_PRODUCER_UPDATE=1`) must equal the
  embedded source's digest, else every kind keeps the executable identity. Cost: +4.8 MB binary (26.3 -> 31.1 MB),
  ~70-105 ms once per process that opens a plan cache. Every code edit now needs the regeneration (the guard test
  fails until then), doc-only edits do not.
- One-time transition: `rgBuildIdent` is in every producer closure, so the DF49 -> DF50 upgrade misses every
  producer kind once (as DF45 itself did). `rgSourceVerified` is a declared cut (trust gate, not content).

## Compositional P (measured, not built): `raw/phaseA/areas.txt`, `plumbing.txt`, `retro-decls.tsv.gz`
P/O changed at 14 of 26 transitions DF24 -> DF50dev. Causes: XD envelope/codec or matcher (DF25, DF29, DF30,
DF39), physical entropy coders only (DF33 lzrc, DF44 pack compressor), planner/index refactors (DF32, DF43),
policy struct fields only (DF27, DF34), cache plumbing only (DF26, DF45, DF50dev), policy + plumbing (DF28).
No transition changed P through pricing alone (0 of 14, all kinds 0): D45-I1's premise has no historical
support. A logical/physical split of P (programs separate from encoded envelopes) would have kept P at 2-3 more
transitions; an admission-plumbing cut at 1. Both are left to DF51 with this evidence.
