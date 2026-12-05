# LR45: avoid repeated authenticated base-page reads

**Result: effective on the targeted repeated-base case; not a default change.**
DF39 `a87a40f2`. This branch preserves an exact encoder patch and separately
an optional alias provider prototype, not a new production encoding or caller.
[Full-text notes](SOURCES.md) cover 13 sources, including two November 2026
preprints and the FAST 2026 study on using existing storage metadata.

## What changed

- A later anchor cannot win if its maximum exact span minus the existing
  locality penalty is already below or equal to the winner. This avoids
  fetching complete redundant candidates while preserving strict first-win
  ties. It cut the exact-duplicate control from 144.9 to 36.2 MB; in the
  original sparse-edit counterexample it did **not** reduce 160.24 MB.
  Checking the backward bound after the forward read helped very little
  beyond the first bound. 28 native cells preserved all record identities.
- The second prototype reuses a page only when every fragment is backed by the
  same authenticated chunk identity, length, and source offset as a canonical
  page. For pages crossing a chunk boundary it compares descriptor sequences
  before admitting the alias, rather than treating the first fragment as
  sufficient. Consecutive aliases merge into compact intervals. Encoder page
  buffers are keyed by the canonical page; stored COPY offsets do not change.
  Proof reads go through an independent, unmodified reader.
- In a real store ingest of the 35.66 MB repeated sparse-edit target family,
  ordinary CDC yielded 552 source chunks. Default 64 KiB encoder pages moved
  from 160.24 MB/2,445 ReaderAt calls to 136.38 MB/2,081 calls with single-chunk
  certification, then **36.63 MB/559 calls** with descriptor sequences. There
  were six alias intervals covering 461 pages. The 16 KiB case moved from
  148.78 to 40.14 MB. Both retained the exact 8,819 B record and independently
  verified whole and boundary reads. These are logical source bytes; the
  initial index scan is excluded and physical traffic was not measured.

## What did not transfer

- Actual Lua 5.4.6/5.4.7 archive versions, the Go toolchain executable, the
  ZeroS3 source and the NGINX tar did not acquire useful repeated CDC page
  identities at the tested geometry. Source/NGINX/gofmt changes were
  controlled edits to authentic input. These holdouts establish exactness,
  not a general performance gain. There is measurable preparation overhead
  with no aliases, and page cache state can sometimes move a call or two.
- Naive LRU left the original amplified fixture unchanged, made some other
  lanes worse, and incurred list-scan overhead. Do not replace FIFO outright.
  Paper indexes require construction and random access expected to outweigh
  their benefits here or do not preserve this encoder's ordering constraints.
- Only a validated immutable CAS-backed reader with the same object version
  and exact chunk geometry can supply aliases. The lab capability is never
  asserted for structural, remote or delta-only bodies. Alias certificates
  do not eliminate the independent target proof or exercise a generic
  untrusted object's entire backing source. For future enablement, first
  gate construction by duplicate descriptor coverage and cap memory/latency.

See the [matched panel](raw/compare.tsv), [actual store qualification](raw/native-cross.txt),
[ordinary ZW3/authority tests](raw/native-engine.txt), and [reproduction](REPRO.md).

Qualification: 28 every-byte baseline cells; the cross-chunk alias panel
preserved 42 paired record identities; the scoped race run passed the
geometry regression and 18 corpus/configuration cells. The actual store
and six ordinary authority/ZW3 tests passed, as did a standard-library-only
single-file build and go vet.
