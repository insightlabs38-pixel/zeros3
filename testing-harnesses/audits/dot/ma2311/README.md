# MA2311: bounded on-demand verifier scratch avoids the pre-pass
Compare the MA2306 pre-pass against lazily growing each reusable buffer by powers of two from validated lengths (256 KiB existing cap). Eight rotated four-arm rounds, 192 exact verified pack identities and entry/payload sequences. Late 256 KiB body control is genuine TAR content placed after small records, not an allocation-only model.

| Lane | Pre-pass alloc / stock | Lazy alloc / stock | Lazy CPU / stocks |
|---|---:|---:|---:|
| Small raw | .585 | .572–.580 | .918 / .968 |
| Small preset | .428–.450 | .475 | .982 / .970 |
| Native cold | .639 | .687 | 1.013 / .967 |
| Mixed | .744 | .777–.786 | .979 / 1.020 |
| Large raw | ~1.000 | ~1.000 | 1.046 / .968 |
| Late large record | 1.000 | 1.001 | .988 / 1.024 |

The pre-pass can allocate less but repeats work even in the large-record controls. Lazy growth uses 21–52% fewer allocated bytes in the small/mixed verified-pack lanes without a consistent CPU penalty in this run; one late large record adds only an earlier small buffer. This is verified payload scratch, not a change to index/header/payload validation or whole-repack latency. Qualify lazy independently. Reproduce with bash ma2311/run.sh.
