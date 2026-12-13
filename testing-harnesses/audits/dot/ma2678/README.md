# MA2678: process-exit checks for a private page-pack publication protocol

Prototype follows LR786, with synthetic pages and one atomic active
locator file. New pack bytes and its name are durable before activation;
the old pack is retired only after the replacement locator is synced.
Every reopen checks all active root references using SHA-256 of the exact
positional read. This is not a ZeroS3 production on-disk format.

`python3 publication-probe.py` ran seven process-exit cuts and one
two-process reader test. Before activation, all six old references
survived. After activation, the new index found every one of 15
references (including the retained old root). A lazy reader on the old
index held a shared root lease and still read its bytes; the writer
waited before retirement. A different root published while it waited.

`node ordering-model.mjs` checked 12 abstract namespace durability
states without losing any referenced pages. Two order controls showed
why barriers matter: activating before syncing the pack's name, or
retiring before syncing the active pointer, admits an invalid state in
the model.

Process-exit tests do not discard the filesystem's dirty cache, and the
abstract model is not a device power-cut emulator. Crash-safe index
recovery, mixed/new format migration, and concurrent latency remain
required before an engine proposal. No production changes.
