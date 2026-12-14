# MA3295: The multipart tail is at admission, not commit

Four clients submit 40 distinct signed parts on fixed deadlines.
Each upload returns the expected ETag and each final part identity
is read back from the store. Five whole marks capture a 32,768-row
inventory containing aliases of a verified part. A fifth control
submits identical work without marking. Both ordinary/race passed
all 2,400 signed acknowledgments and final part checks.

Median ordinary p95 over four repetitions, milliseconds:

| Occupancy and metric | Stock before | Detached growth | Exact reserve | Stock after | No mark |
|---|---:|---:|---:|---:|---:|
| Sparse scheduled response | 7.43 | 3.16 | 3.69 | 9.39 | 1.24 |
| Sparse pre-ingest lock | 6.38 | 1.45 | 2.64 | 8.36 | <0.001 |
| Dense scheduled response | 14.53 | 17.97 | 10.87 | 19.00 | 1.23 |
| Dense pre-ingest lock | 12.68 | 16.39 | 8.62 | 18.19 | <0.001 |

The commit lock p95 was 70–91 ns ordinary. Admission delay
includes time blocked at requireUpload before hashing or ingest.
Total stop-the-world GC pause was sub-millisecond in ordinary
rows; this does not rule out concurrent GC assists or host
scheduling. The race lane also has little no-mark delay, but large
outliers with marking; use it for exactness, not throughput.
Sparse growth and dense reserve are different candidates. No
default selection until real session shape and lock-hold
optimization qualify together.

[HATS](https://www.usenix.org/system/files/fast26-ren.pdf), §§3–4,
motivates measuring foreground and maintenance together rather
than reporting allocation in isolation; its replica routing has
no equivalent here. [Shaving the Peaks](https://www.usenix.org/system/files/osdi26-lyu.pdf),
§6, separates marking pressure, resource contention and timing.
We measured admission, scheduling and GC separately without
transplanting a distributed collector or rate policy.

[Ordinary receipts](raw/focus.log) · [Race receipts](raw/race.log)
