# MA2693: typed rows and private scratch for the export manifest pass

Apply to MA2687 engine `5234de15eb6dabde5126932dc682619809a3f546`.
The export planner consumes verified binary rows without materializing
digest strings; the manifest writer does not need rows. Both reuse a
private pack handle/scratch buffer scoped to the scan. Loose manifests
still hash their exact bytes. Legacy-copy callers keep the owned decoder.

| Real curl manifests: plan plus manifest emission | Previous | Typed/scratch |
|---|---:|---:|
| Packed | 2.85 ms / 891 KB / 8,834 allocs | 1.27 ms / 441 KB / 2,547 allocs |
| Loose | 3.92 ms / 1.48 MB / 9,674 allocs | 3.64 ms / 1.37 MB / 7,575 allocs |

Five-run medians. Each lane used 420 manifests, 423 chunk occurrences and
an identical 66,144-byte manifest section. This benchmark hashes the
manifest section and does not measure payload coding or full-export speed.

Four focused and four race checks passed, including canonical export,
format effects, and the DF89/DF90 restore lifecycle.
