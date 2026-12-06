# MA145 proof-only CAS early evidence

Incumbent is MA144 (6e58b4f5d55 source), not stock DF44. Packed scratch is localized to a disposable result; extra streaming applies only to proof of loose content and still checks an active publication and rereads when it completes. Both candidates passed independent returning-read parity and active loose publication tests.

| Lane, 24 samples per engine variant | MA144 alloc | Packed only | Packed plus loose streaming |
|---|---:|---:|---:|
| Chunk pass / warm | 28.50 MB | 0.34 MB | 0.34 MB |
| Chunk pass / cold local | 28.50 MB | 0.34 MB | 0.34 MB |
| Chunk pass / true loose | 28.81 MB | 28.81 MB | 0.49 MB |
| Whole Verify, 12 packed ingests | 33.83 MB | 21.07 MB | 21.07 MB |

All serialized Verify reports matched exactly in this stage. The original small whole-Verify sample was called small-loose in raw files but used the default small-object segment mode; classify it as small default/segmented ingest, not positive evidence for a truly loose storage layout. A follow-up compares physically confirmed loose and segmented fixtures under the same command, as well as authenticated remote Verify and unchanged normal reads. Initial local throughput varied; qualify before selecting a winner.

Reconciliation at this checkpoint: development remained DF44 f59a37a6; Duet F19–F21 at b965e7f646590664c27cc2aef1ed41eb63d583ab concern ingest representation, optimization cache identity and retained alternates, not transient verification. DF48 planned reachability reuse should remain separate: MA145 still performs every read/digest requested.
