# DF40 design: lossless journal, metadata and small-object storage

## 1. Authority graph (unchanged contract)
- **Authoritative.** The *logical journal*: the exact byte stream of v1 frames (`ZSJ1`, offsets, sequences, CRCs).
  It is bounded by the ack watermark (`visibility.ack`). Everything else is derived from it or bound to it.
- **Derived, bound by digest.**
  - The namespace checkpoint (`namespace-v4.zck`) binds a prefix by 16 MiB block SHA-256s and the last frame's CRC.
  - Sealed segments (`journal/history/seg-*.zjh`) are a *representation* of a prefix of the logical stream.
  - The descriptor (`journal/history.zjm`) binds those segments by SHA-256 and binds the prefix end by
    End/LastSeq/LastCRC.
- **Not authoritative.** The raw bytes of `visibility.log` below the sealed end. They are retired (hole-punched)
  only after the descriptor is durable, and logical offsets never move.
- **Manifests** are authoritative for object bodies, as before. A binary manifest record (FB09 `ZMF2`, now the
  default for new stores) is the same `manifestV1` value in another encoding, bound by the journal's
  manifest SHA-256 exactly as before.

`journalLog` is the only reader of the logical stream. It is an `io.ReaderAt` that serves:
- `[0, sealedEnd)` from verified segments (block CRC-32C per read);
- `[sealedEnd, size)` from the raw file.

Every in-process consumer was moved to it. Raw-file access remains only in the appender and in the punch.

## 2. Reader/writer inventory
| consumer | reads | sealed path |
|---|---|---|
| owner/shared open (replay, `judgeTail`, watermark, last CRC) | logical | segments verified at open; damage below sealedEnd refuses |
| checkpoint adopt/binding (`nsAdopt`, `nsGenBinding`, legacy V2/V3) | logical prefix hashes | descriptor block hashes + SHA-256 tail state (B3) |
| checkpoint build/freeze, projection cursor, similarity, `journalRoots`, authority memo | logical | through `journalLog` |
| deep verify (`reachabilityScanOpts`) | every frame | every sealed block inflated and CRC-checked |
| `journal inspect` | logical, under shared lease | reports sealed_end/segments/status; SHA-256 is of the logical stream |
| `journal salvage` | logical | refuses refused history; a cut below sealedEnd unseals |
| `journal seal` / maintenance / gc | logical → segments | §4 |
| `journal unseal` | logical → dense raw | §5 |
| DF38 managed backup | files | copies descriptor and segments like any file (test: restore reader/local) |
| appender | raw tail | unchanged; seals never cover undurable bytes |

## 3. Formats
- **Compact PUT payload (B1).** The FB09-era `ZJP1` encoding of a type-9 payload: raw UUIDs, digests and MD5
  ETag. It now appears in v1 frames when the store records `journalcompact`.
  - Replay accepts it under `journalcompact`, or under `journalbin`+`journalgroup` (J2, unchanged).
  - Frames, sequences and CRCs are unchanged.
  - Unusual shapes fall back to JSON per record.
- **Segment `ZJH1`.**
  - Layout: a 64 B header (store ID, logical range, first/last seq, block count); independent frame-aligned
    DEFLATE blocks (~256 KiB logical, level 6); a 32 B index entry per block (logical off/len, compressed off/len,
    codec, CRC-32C of the logical bytes); a SHA-256 trailer over everything before it.
  - Blocks never split a frame. A damaged block loses only its own frames from a readable copy.
- **Descriptor `ZJM1`.**
  - Fields: store ID, generation, End, LastSeq, LastCRC; the checkpoint hash-block size, the whole-block SHA-256s
    below End and the marshalled SHA-256 state of the partial block at End; the segment chain (start, end, first/last
    seq, size, SHA-256); a SHA-256 trailer.
  - Decoding is canonical and bounds-checked. Segments must tile `[0, End)` with a consecutive sequence chain.
    Fuzzed.

## 4. Seal publication (crash points tested by SIGKILL)
1. **Fence.** `ensureFeature(journalseal)` (FORMAT.json durable). New stores carry `journal_seal: auto` and fence
   lazily here; legacy stores need `journal seal -upgrade`.
2. **Stage.** For each new segment, stream frames from the logical reader, validating magic, version, type,
   length, sequence and CRC. Then write blocks, index and trailer, and fsync. Re-read the staged file as a reader
   would: SHA-256, structure, every block inflated and byte-compared with its source. *(cut: `seal-segment-staged`)*
2. **Rename.** Rename into `history/` and fsync the directory. *(cut: `seal-before-descriptor`)*
3. **Commit point.** Write the descriptor (tmp + fsync + rename) and fsync the directory.
   *(cut: `seal-descriptor-published`)*
4. **Retire.** Under the reader lease (no shared opener) and `punchMu`, punch `[0, sealedEnd &^ 4095)` with
   PUNCH_HOLE|KEEP_SIZE. Without the lease the punch is deferred to the next seal. *(cut: `seal-before-punch`)*

The limit is the durable end, or the published checkpoint when that covers ≥ the policy minimum (1 MiB). Seals
never cover bytes the ack watermark does not. Each cut opens to the same namespace, history, contents and
logical bytes, and a rerun converges (`TestDF40SealKill`). Debris from a failed stage is removed by the next seal.

## 5. Unseal (rollback)
1. Make a dense logical copy (tmp + fsync), check its SHA-256, rename it over `visibility.log`, and fsync.
   *(cut: `unseal-dense-installed`)*
2. Move the descriptor to `journal/quarantine/unseal-*`. *(cut: `unseal-descriptor-moved`)*
3. Move the segments to the same quarantine.
4. Clear `journalseal` and `auto`.

Every intermediate state opens. `journalcompact`, if present, stays: older builds still refuse compact frames.

## 6. Detection (open refuses with `errSealedHistory`/`errJournalRefused`; tests in `TestDF40SealDamageRefuses`)
| fault | caught by |
|---|---|
| segment missing / truncated / bit flip / swapped | per-file size + SHA-256 against the descriptor at every open |
| descriptor missing while raw prefix is retired | SEEK_DATA finds a leading hole |
| descriptor bit flip / foreign / wrong digest / overstated end | descriptor SHA-256, store ID, segment SHA, raw size |
| descriptor names the wrong last frame | last-frame CRC check at open (added after the mutant `seal-index-not-checked-against-chain` survived) |
| re-sealed index with valid digests | structural index parse (tiling, extents) |
| re-encoded block, digests recomputed | block CRC-32C on every read; full replay and deep verify refuse |
| re-encoded block with a frame forged *and* frame CRC recomputed | block CRC (`block-crc-stale`); checkpoint block hashes |

The detection boundary is no weaker than DF39's:
- every open hashes every segment file (DF39 hashed the raw prefix);
- every byte a replay or deep verify consumes is CRC-checked twice (block, then frame).

## 7. Fences and compatibility (`TestDF40Compat`, `TestDF40PrefeatureBinaryManifests`)
- New stores record markers only (`journal_seal`, `journal_compact`, `manifest_binary` = `auto`), which older
  builds ignore.
- Each feature is made durable immediately before the first record that needs it: `journalseal`, `journalcompact`,
  `manifestbin`.
- **DF39** opens a DF40 store until then. Afterwards it refuses it by feature name and changes no byte.
- **A pre-Features build (dfbb)** refuses:
  - compact frames (JSON error at replay);
  - sealed logs (bad magic at offset 0; it truncates only torn headers);
  - binary manifests (stats fails, gc refuses to delete anything). Contents are intact.
- DF40 never upgrades a marker-free store implicitly. `journal seal -upgrade` adopts seal+compact explicitly.
- The `ZEROS3_JOURNAL_SEAL`, `ZEROS3_JOURNAL_COMPACT` and `ZEROS3_MANIFEST_BINARY` switches set to `off` create
  stores that older builds keep reading. Legacy copies clear the markers.
- Authority revert now keeps journal-shape features. Before, it dropped them, and a store with compact or J2
  frames then refused to replay.
- **One-way once used.** After a store has written compact frames or binary manifests, no older build reads it
  again: history is never rewritten, unseal keeps `journalcompact`, authority revert keeps both features, and a
  legacy copy refuses such a store. This is the same contract as the J2 `journalbin` fence. Operators who need an
  older build to keep reading a store create it with the off switches.
