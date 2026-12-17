# MA5006: capped quiet-merge live CLI repeats without physical change

Rehydrated the previously verified pristine DF123/124 Linux amd64 CLI
binary; no Go compiler or new producer stamp required. Signed writes
created twelve real packs, precompressed one at a time. Identical local
seed images drove two signed manual-maintenance arms on ext4.

- Cap one, three successive epochs: 6,978 + 6,947 + 6,973 = 20,898
  reported writer bytes. Each chose eight, deferred seven, retired zero.
  Pack IDs, counts (12) and allocated bytes (98,304) never changed.
- Cap eight: first pass retired eight originals into one replacement,
  12→5 packs, 98,304→90,112 allocated bytes; the next two passes did no work.
- All twelve signed bodies in both arms were byte-identical on reopen and
  deep verification passed. No raw-only candidate was selected.

Writer counters are engine accounting, not device-write measurements.
This isolates a repeated physical no-op; it does not show that skipping
every single admitted optional source is safe. Preserve other reasons,
same-tier co-batches, incompressible/mixed data and existing constraints.
