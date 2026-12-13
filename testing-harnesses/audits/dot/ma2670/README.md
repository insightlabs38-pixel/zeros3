# MA2670: confirm snapshot page sizes on an actual ext4 filesystem

Extract the exact DF89/DF90 metadata page encoder/chunker and change only
the leaf cut in the experiment. Use real CMake/curl/nginx paths and file
sizes, canonical deterministic synthetic row IDs, and 1% scattered
same-size updates. The stock path and the parameterized stock-equivalent
path produced identical old/new roots, page counts, and bytes in all
three cohorts. Existing pages are re-read and SHA-256 verified before
reuse. New page files are synced before reporting actual stat blocks.

| Archive | Allocated bytes of newly written pages, stock → small | Pages visited, stock → small |
|---|---:|---:|
| CMake (29,126 keys) | 1,875,968 → 1,204,224 | 475 → 958 |
| curl (4,574) | 294,912 → 188,416 | 71 → 139 |
| nginx (500) | 28,672 → 16,384 | 10 → 18 |

Smaller pages made each scattered rewrite cheaper, but emitted more files
on CMake/curl and increased their initial allocated page bytes 5%/3%.
This measures only data blocks attributed to the page files, not the
directory/journal, syscall latency, graph marks or full store behavior.
There is no default recommendation. LR784 explains why packing away
small-file slack without GC can lose the space benefit again.

Run `bash run.sh <pinned zeros3.go> <cmake.tar.gz> <curl.tar.gz> <nginx.tar.gz>`
on Linux, with TMPDIR on the filesystem under test. Use LR783's input
digests. No ZeroS3 production source or store is changed by the harness.
