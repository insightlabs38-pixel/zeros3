### Scrubbing sealed packs

Use a physical scrub to verify sealed pack bodies, record headers, indexes
and checksums. This is distinct from reachability and whole-object
verification. For a bounded pass:

```sh
./zeros3 scrub -store /srv/zeros3 -max-mib 128 -workers 2
```

The report's `assigned_pack_bytes` counts the declared pack file lengths,
including offloaded packs. It is not the amount allocated on local disk
or a hard limit on origin transfer. An oversized first pack can produce
a report with no packs assigned; use `next_pack_bytes` to choose a bigger
limit, or `-max-mib 0` for an unbounded scan.

For the next pass, use the previous report's `last` value as the
`-after` argument. Do not use `next` as `-after`: that would skip the
next pack. A cursor is a position in the current sealed inventory, not
a snapshot. In particular, a new pack that sorts before the saved cursor can be outside the resumed suffix. If you need
coverage of one inventory, stop processes that publish, move or retire
packs for the entire series (or run one scrub against a quiescent copy).
Restart from the beginning after intervening inventory changes when
coverage is required. ZeroS3 rejects a cursor whose pack is absent.

A scrub with findings emits a JSON report and exits unsuccessfully.
The report counts all issues, but lists only a bounded number. If the
issue count exceeds the number of listed issues, the report is incomplete
and `repair -scrub-report` refuses it. Re-scrub a smaller pack range
if that can produce a complete report; do not treat a truncated report
as permission to overwrite a pack.
