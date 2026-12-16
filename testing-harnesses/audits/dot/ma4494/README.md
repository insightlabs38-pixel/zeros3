# MA4494: tested authenticated concat seeks and exact wire overhead
Use the untouched engine's real concat marshal, parse, authentication, full reconstruction and range reader from existing Vortex locators. Byte-exact 128 headers × four files × six grids (3,072) and all 24 full reconstructions pass both ordinary and race. The source counts include authenticated bodies but not physical I/O. Raw packed estimates below replace modeled reference charges with exact wire and actual pack record headers, while still excluding pack index, compression, fs allocation and root-store bookkeeping.

| Two-version raw pack+wire estimate | Whole leaf | Best alternative |
|---|---:|---:|
| One field edited | 1,694,494 | Whole leaf |
| Scattered edits | 3,288,070 | 2,006,110 at 1 KiB |
| 256 rows appended | 3,564,474 | 2,134,266 at 4 KiB |

For the append witness, 128 64-byte headers fetch 1.796 MB with whole-leaf members and 0.524 MB with 4 KiB parts; both issue 128 component reads. The 4 KiB wire itself is 22,321 bytes per current recipe rather than 8,881 whole-leaf. This is an existing codec and in-memory source validation, not integrated Vortex support or read-speed evidence. Keep the native ordinary-CDC physical reference (MA4490) separate from the experimental concat cost.
