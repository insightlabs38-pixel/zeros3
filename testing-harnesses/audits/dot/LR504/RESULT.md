# LR504: one pack, smaller contexts, independent cache assumptions

Reserve the first 48 libpng or Pingora manifests for training and stage only the remaining 144 objects and their exact referenced rows. Compare automatic, training-only 4 KiB COVER, small literal prefix, and the automatic context's 4 KiB suffix when one exists. Every native pack fully verified. All 48 model rows replay exactly from the included numeric receipts.

The automatic policy declined a context on the smaller evaluated packs. Literal prefixes saved physical blocks only on metadata-rich inputs: libpng **159,744→147,456 bytes**, Pingora **200,704→192,512**. The 4 KiB prefix gave smaller gains. When manifests were uncached but dictionaries cached, 4 KiB window totals for the literal prefix were close to stock (180→178 libpng, 208→217 Pingora). Under fully cold assumptions, they increased (180→316 and 208→349). The no-metadata controls did not change.

These are real pack allocation and modeled record windows, not device results or a default recommendation. Cold dictionary loads also validate the native full index; that cost is outside this interval model and is being measured separately. This is a storage-versus-first-use tradeoff, not a free smaller layout.

Reproduce the model without rebuilding packs: decode each `numeric-*.tar.gz.b64` into one local directory, copy `focused.log` alongside, then run `python3 replay.py <directory> <directory>/focused.log`. Receipts contain only ordinals, offsets, lengths, codec identifiers and query-to-row indices.
