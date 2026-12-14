# LR875 · Exact packed point reads avoid file opens on a warm cache

The LR873 on-disk frames were verified independently, then the same
DEFLATE and CRC/key checks were used for both layouts. A packed
reader opened one descriptor and read a 6,957-byte index; the loose
reader opened 576 files per sparse run and 676 per sweep. No payload
overfetch difference: all 10,016 measured decoded replies matched
a byte-hash oracle. Four balanced pairs per lane.

| Workload | Packed/loose allocated | Packed/loose CPU | Packed/loose wall |
|---|---:|---:|---:|
| 16-key repeats | 0.936× | 0.753× | 0.726× |
| All 169 shuffled keys | 0.921× | 0.735× | 0.716× |

The sparse lane improved in all four pairs. One packed sweep
instead took 4.8× loose wall time, so do not promote the sweep
median without equal-code and GC controls. OS page cache was warm.
Index setup was measured separately, read-only, and no disk format
was changed. LR876 adds the controls; MA3197 checks native optimizer
graphs using a small packed shadow only.
