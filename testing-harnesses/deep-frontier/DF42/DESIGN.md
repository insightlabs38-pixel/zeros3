# DF42 design: shared compiled delta programs for served reads

## Problem (Phase A, DF41 engine)
A served read opens a fresh `authCtx`; every delta body it touches decodes the program frames (XD) or segments
(ZW2/ZW3) covering its range, then executes them over the bases. Those programs are immutable functions of the
record's content-addressed pieces, yet nothing outlives the request. Warm XD 4 KiB range: 0.4-0.5 ms CPU, ~1 MB
alloc, 75% in `xdDecodeFrameWith`; a ZW3 history version (rsp-node, 50 MB, depth <= 3): 2.7 ms per 4 KiB, 75 ms
per 1 MiB, 4.1 s / 6.5 GB alloc per whole read, 60-80% in segment program decode at every level of the chain.

## Mechanism (`zeros3.go`, section "shared compiled XD frame programs (DF42)")
- `xdProg`: a frame or segment compiled to struct-of-arrays (start relative to the unit, base, base offset,
  offset of literal or residual bytes) plus one packed byte array holding only literal and residual bytes
  (17 bytes per operation instead of 80 + the inflated program). `xdCompile` refuses anything that is not an exact
  contiguous cover of the unit with consistent lengths; nothing is trusted beyond what the decoder validated.
- `xdProg.ops` materializes at most 256 operations covering a requested range into pooled scratch; literal and
  residual slices alias the shared bytes with capacity clamped to length (`exec` only reads them).
- `xdProgCache` (Store.xdprogs): byte-bounded LRU (16 MiB; `ZEROS3_XD_PROG_CACHE_MIB`, 0 disables, test switch),
  single entry <= budget/8. Key = SHA-256 over (tag, decoder version, record SHA, size, ordered piece list with
  lengths) + frame + segment. No path, UUID, mtime, generation or offset: a record rewritten to another program
  has other pieces, so another key; an identical program shares it.
- Admission: first sighting decodes on the request's own path (no compile, no lock held) and is remembered in a
  bounded FIFO (4096 keys); the second sighting compiles and admits. A request whose range starts exactly where
  the previous served range of the same content ended (bounded FIFO of 1024 contents) is a sequential scan and
  admits on first sighting.
- Coalescing: one leader decodes a key; waiters take its result. A leader that fails (I/O, cancellation, corrupt
  input) stores nothing and its waiters decode for themselves; its error stays its own. No lock is held while
  decoding; waits follow the acyclic base order (a program depends only on its own pieces and its bases).
- Scope: only `authOpenReader`'s served context sets `authCtx.pc`. Proof (`authProve*`), deep verify, pricing,
  planning, repair, migration and `authObjAt` contexts never consult it. `purgeReadCaches` purges it.

## What is unchanged
Formats, records, envelopes, digests, the windowed frame digest check on whole-frame reconstruction, depth and
base validation at body open (every request still loads the current record and opens its bodies), fallback and
error classes, remote fetch, chunk/manifest caches and their budgets.
