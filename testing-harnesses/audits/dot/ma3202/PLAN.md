# MA3202 · Disposable tiny-cache publication, cuts and restart

Take the exact packed-read and presence-hint prototype through an
offline, fixture-only export and real store reopen. Refuse the export
unless the old files and entire replacement fit together; sync a
temporary group, atomically publish it, then remove only matching
loose inputs. Stop at two marked cuts and verify originals remain
usable before cleanup. Reopen and validate checked graph/cache hits;
remove the disposable group and verify normal recomputation restores
the same graphs. No journal, default, or unsupported concurrent
compaction claim. The compactor is test code, not a production path.
