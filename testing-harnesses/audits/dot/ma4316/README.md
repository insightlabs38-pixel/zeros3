# MA4316: byte-identical URL LIST with less output growth

Six rotated native ordinary rounds, with four signed 128-key
pages per arm. Independently factor bounded sampled reserve and
unreserved run append in LIST only. All cursor pages and controls
are exact. Existing signed URL and XML conformance also pass
under normal and race (120/20 timed cells).

| Page | Stock CPU | Reserve | Runs | Both |
|---|---:|---:|---:|---:|
| Long ASCII URL | 2.702 ms | 2.686 | 2.140 | 2.303 |
| Escape-heavy URL | 7.574 ms | 3.296 | 5.516 | 3.939 |
| Long mixed URL | 3.089 ms | 3.162 | 2.660 | 2.354 |
| Short URL | 0.694 ms | 0.717 | 1.069 | 0.969 |
| Plain XML control | 2.708 ms | 3.143 | 2.751 | 2.960 |

Escape-heavy reserve cut allocated bytes 7.13 → 3.45 MB
(−52%) and beat stock CPU and allocations in all six runs.
ASCII runs beat stock CPU 6/6 with no allocation change.
Neither control activates a useful change and their short,
noisy CPU panels do not demonstrate performance parity. The
combination is not uniformly the fastest. No wire or signer
change. Test MA4322 against sparse sampled expansion before
recommending reserve; keep experiments off by default.
