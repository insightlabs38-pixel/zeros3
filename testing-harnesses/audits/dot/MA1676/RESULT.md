# MA1676 | Isolate the legacy JSON target from compact decode allocation

Warm signed LIST over the same DF77/78 packed/mixed-manifest routes as MA1673, with request scratch in both arms. Move only the JSON unmarshal target into its own function. Both paths perform the exact same load, hash, decode, and error behavior; the compact branch no longer shares a Go value whose address is passed to generic JSON unmarshalling.

| Format | Allocated B/request, stock decode → separated | Allocations/request |
|---|---:|---:|
| Compact binary | 420,891 → 333,512 | 2,250 → 1,830 |
| Legacy JSON (including separate fallback) | 789,583 → 789,168 | 3,707 → 3,701 |

The compact path avoids about one allocation per row. All 504 warm signed responses match. Compact CPU changed 0.93 → 0.83 ms and legacy from 3.97 → 3.85 ms in this short run; treat allocation as the stronger result. MA1677 independently measures before and after with the listing bundle and checks actual compressed routes. No format or error changes.
