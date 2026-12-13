# MA2673: compare source identity waves with existing incremental replication

For ordinary native namespace replication, MA2661's identity-only wave
cuts descriptor bytes on unchanged reruns. Test the current product's
incremental namespace option as a direct alternative on 12 identical
curl archive objects, with both peers advertising projection.

Three repeated signed runs produced these non-discovery response totals:

| Mode | Requests | Response bodies | Allocated per run, approximate |
|---|---:|---:|---:|
| Ordinary | 3 | 102,576 B | 2.38 MB |
| Identity wave experiment | 3 | 13,872 B | 0.73 MB |
| Incremental, first use | 2 | 164 B | 4.81 MB |
| Incremental, warmed | 2 | 164 B | 32 KB |

All bodies and histories remained exact, no writes issued, and the
focused comparator race check passed. The existing feature verifies
equal roots and does not enumerate unchanged objects. This deliberately
reports zero newly discovered objects, unlike the ordinary per-object
census that counts all 12. Cold extra allocation is consistent with
building two dense projection trees; MA2666 and MA2671 address that
separately. Prefer the existing warm path where its reported semantics
and availability fit, rather than adding another default wire path.

Run `incremental_control_test.go` on the MA2661 candidate, with the
pinned curl archive in `MA2661_CURL`; scoped commands and logs included.
No new engine change was made.
