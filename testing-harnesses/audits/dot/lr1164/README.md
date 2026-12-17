# LR1164: bounded native restore mapping and read-frontier semantics

Current same-store native restore materializes three row-count
arrays of source names, destination names and mapping errors
before sending its first request. Its ordered transport uses
only the current contiguous window. A persistent bounded map
can discard only settled members, reuse queued members after
a partial reply, and return precisely the old fallback index.

The exhaustive ordinal model compared outgoing windows, logical
outcomes and fallback index across 49,104 schedules with
pure mapping, invalid keys, unknown/empty/partial answers,
and unsupported replies on first or second window. The
bounded version did not remap keys. With a synthetic million
rows the three existing 64-bit arrays account for 48 MB of
element slots before strings/errors; initial refusal at width
64 needs only 64 mappings rather than a million. These are
geometry results, not latency or overall heap claims.

[Cumulus](https://www.usenix.org/legacy/events/fast09/tech/full_papers/vrable/vrable_html/index.html)
§3 separates root-led metadata traversal and full vs partial
restore. [Spice, OSDI 2026](https://www.usenix.org/system/files/osdi26-holmes.pdf)
separates bulk metadata setup from memory-page reconstruction;
its process/VMA timing doesn't transfer to object restores.
[LogDrive, OSDI 2026](https://www.usenix.org/system/files/osdi26-vickers.pdf)
§4 uses fault-injection simulation to test pagination and
ordering invariants at higher layers. These give a useful
evaluation pattern, not permission to change ZeroS3's witness.

First price bounded mapping in the existing protocol. Separate
later idea: `showSnapshotRemote` still buffers its whole
JSON response and unmarshals all entries, with a bound of
four times the 256 MiB descriptor payload. A two-pass
bounded spool could preserve whole-response acceptance before
writes; immediate streaming commits would not preserve that
property on an incomplete response. Any later prototype must
quantify both client/server memory and local disk I/O,
unchanged parse/retry outcomes, and behavior on short responses.
