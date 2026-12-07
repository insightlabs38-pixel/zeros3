# MA244 complete: allocate decoded prefix keys once

**Selected ordinary audit overlay.** ZMP1 previously cloned the stored shared prefix, then appended the encoded suffix, often allocating and copying it again. One owned slice of the exact validated size preserves the same bytes and digest, parser ordering, and page bounds. Raw read scratch can be reused when decoding returns. Branch/leaf APIs, physical layout and decoder failures remain unchanged.

140 native reads across Git, wide, short keys and a 129-value string dictionary. The five modes separate key allocation and coalescing objects into one slice, with duplicate stock timing.

| Geometry | Stock → single-key cumulative bytes | Stock → single-key allocations | Paired median wall | A/A |
|---|---:|---:|---:|---:|
| Git | 2.07→1.76 MB | 23,430→18,809 | .861× | .973× |
| Wide | 6.58→5.01 MB | 44,250→38,048 | .895× | .972× |
| Stable | 4.45→4.06 MB | 66,418→50,035 | .888× | 1.069× |
| Dictionary | 2.77→2.57 MB | 41,447→33,256 | .890× | .965× |

Contiguous object storage saved allocation count but increased cumulative bytes on its own in every case; both changes were slower than single-key allocation on some cases. This is not chosen. Four harnesses checked 9,192 routine mutations/truncations and raw scratch overwrite; complete row values and errors matched. Exact patch: 11 native and 10 race tests, standalone build and vet, plus 20,018 exact differential fuzz executions without failure. The initial fixture compile and interrupted race cache attempt are archived separately from clean runs.
