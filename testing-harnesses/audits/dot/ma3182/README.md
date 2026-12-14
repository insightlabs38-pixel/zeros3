# MA3182 · Libarchive transfers the local reuse gain under overlap

All 36 independently checked materializations matched the reopened
25.91 MB libarchive source. The two-reader case intentionally starts
both backgrounds together. Three rounds per arm; stored payload is
checked local read volume, and overlap is actually tracked logical
payload held by active contexts, not RSS.

| Two readers | Checked reads | Payload read | Cumulative Go allocation | Held overlap |
|---|---:|---:|---:|---:|
| 8 MiB each | 1,449 | 195.72 MB | 258.83 MB | 16.77 MB |
| 12 MiB each | 718 | 88.02 MB | 147.19 MB | 25.17 MB |
| 16 MiB each | 524 | 61.72 MB | 119.85 MB | 33.55 MB |

At 12 MiB the single-reader case also cut checked reads 725→359 and
allocation 129.84→73.93 MB. Two-reader median CPU was 0.627× stock
at 12 MiB versus 0.980× for the unchanged control. No output or
serving-cache admission changed. Extra live payload is a cost, not an
allocation saving. Prefer testing the smaller uplift: MA3183 limits
it to two live eligible contexts per store, checks fallback/early
release and a signed foreground range before any clean patch.
