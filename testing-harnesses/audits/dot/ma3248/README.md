# MA3248: One ordered multipart run instead of a root-sized row per upload

A scan previously copied the upload-pointer list and emitted one
manifest-shaped step per session, then sized manifest UUID lookup
as if those rows all held manifests. Substitute one run at exactly
the same position and keep the existing per-upload and per-part
visitation. No empty upload is skipped, and no manifest, payload,
reference or ordering check is removed.

| Synthetic roster | Allocation stock → one run | Median time A / B / A |
| --- | ---: | ---: |
| 1,024, mixed populated | 0.784 → 0.306 MB | 0.69 / 0.41 / 0.69 ms |
| 16,384, mixed populated | 15.32 → 3.83 MB | 9.94 / 5.18 / 10.30 ms |
| 65,536, mixed populated | 64.37 → 15.06 MB | 44.85 / 26.96 / 41.27 ms |
| 65,536, additional sessions empty | 61.44 → 12.14 MB | 37.59 / 15.62 / 33.24 ms |

Three native method repetitions with duplicate stock, existing single-decode
arm fixed in both paths. Tiny timing controls were noisy.
This is a scan-allocation result, not an end-to-end HTTP claim.

Normal and race tests compare current/history/snapshot and multipart
roots across one-manifest analyzer blocks, with ordered observation
and without it. Canonicalize only the manifest digest table whose
insertion order already comes from a Go map. The real shared loose
lifecycle fixture also verifies expiry/reopen. No persistent format
or production stamp in the trial; port the standalone proof to
DF97/98 before recommending the optimization.
