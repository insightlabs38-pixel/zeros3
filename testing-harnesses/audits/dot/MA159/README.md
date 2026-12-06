# MA159: check V4 namespace bytes once at open

The old engine hashed the entire generation, then read and parsed
every page again. The selected path hashes the complete original
byte stream while checking CRCs, page geometry, row payloads and
counts from the same private bytes. An ordinary bounded pipeline
maintains parallelism; small files, single-processor runs, and
>1 MiB pages use the serial path. The journal, header and format
remain unchanged. Binding contradiction outranks generation-body
damage, and file digest failure still outranks structural damage.

| Proof fixture | Old logical file reads | Selected logical reads | Paired elapsed, P2/P4 |
|---|---:|---:|---:|
| 60k objects, some history | 18.34 MB | 9.19 MB | 0.958× / 0.717× |
| 16k objects, more history | 12.80 MB | 6.42 MB | 0.927× / 0.800× |
| 700 objects | 0.188 MB | 0.095 MB | 0.672× / 0.649× |

Counts measure bytes requested by the proof, not physical disk
reads. In the 60k fixture, requests fell 563→142 and cumulative
allocation ~2.14→1.56 MB in the four-processor experiment. A
serial-only scanner was slower on larger fixtures, so do not
interpret half the bytes as half the wall time. Pipeline and
fused-row controls are kept independently.

Whole native SharedOpen on an actual 4,200-object published store,
24 alternating repetitions: 8.29→7.32 ms median, paired 0.898×,
and 9.05→8.27 MB cumulative allocation. All used the same generation
digest and verified an actual object. This is warm local only.
