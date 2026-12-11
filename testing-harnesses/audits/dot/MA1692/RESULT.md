# MA1692 | Direct history step enumeration saves memory but timing needs isolation

Three native DF77/78 arms: stock, direct current-root enumeration (MA1686), and both current plus historical enumeration directly from pinned namespace views. Online marks and locality observers retain the existing ordered path. All 63 exact GC reports and 126 signed live checks match.

| Roots | Allocated B, stock / direct current / both |
|---|---:|
| 6,144 current, no history | 10,765,440 / 9,741,792 / 9,741,776 |
| 1,024 current / 2,048 history | 6,593,984 / 6,504,224 / 6,258,800 |
| 1,536 current / 6,144 history | 17,658,976 / 17,503,400 / 16,480,344 |

Heavy historical input saves 6.7% in bytes, but median CPU worsened from 35.06 to 50.57 ms and observed timings have large outliers. Do not port the history path as-is. MA1695 isolates the history phase and Go GC cadence before assigning cause. Current-only build remains separate.
