# MA1399: drop references to payloads already appended to a pack

On top of MA1396's worker-local input, clear each consumed result slot after the synchronous append returns. Observe the peak discarded payload capacity still reachable from one sampled window after writing its first three quarters. No change to bytes allocated up front or to the count of outstanding worker windows.

| Shape | Ordinary retained consumed-payload capacity | Clear consumed slot |
|---|---:|---:|
| Compressible | 515 KB | 0 |
| Mixed | 938 KB | 0 |
| Incompressible | 1.18 MB | 0 |

24 native repacks reopened and deep verified with exact pack IDs and sampled objects. Timing was mixed, overall allocation essentially flat. The eliminated references are direct observations at the writer boundary, not whole-process peak RSS. Qualification of the tiny ownership add-on with the existing input cleanup follows on a clean DF71/72 patch.
