# MA2262: 4 KiB zero tiles miss genuine SQLite zero-heavy histories
Generate real SQLite database versions with populated versus zeroblob-heavy
pages in the same schema. Versions arise through actual SQL writes and
quick_check passes. Ingest current plus two archived versions and build real
similarity indexes in three rotated arms: stock A, identical stock B, and
the exact 4 KiB zero-tile path. All 36 builds match native catalog/run bytes,
restored current content and source request counts (33 requests, 31,735,808
bytes per apply on either fixture family).

The zero-heavy database elided only 28,620 bottom-k window calls (about 0.09%);
populated data none. Paired whole CPU against either stock label was ~1.01×
on sparse and 0.98–1.00× on dense. The remaining phase (without read/hash)
was flat within identical-stock variation. No gain or default.

The offline file-aligned diagnostic explains why tiles merit a narrower
follow-up: with the exact 15-byte lookahead, roughly 16K, 16.25M and 27.77M
zero windows qualify at 4 KiB, 1 KiB and 256-byte tile sizes on the
zero-heavy files. The populated controls have zero, six thousand and eleven
thousand respectively. Real reader block alignment differs, so these
are occupancy estimates, not native timings. MA2265 tests all three sizes.
