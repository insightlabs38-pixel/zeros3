# MA517 complete: verification copy mattered for compact, not consistently for JSON

Actual valid V1 compact and JSON store journals, 12,416 native appends each after scaling ordinary 97-frame fixtures. Six processes with two same-binary aliases. 6,912 exact sweeps; validated counts/offsets/sequence and byte-exact callbacks in the apply lane. All physical accounting matched: compact 6 ReadAts and 5,550,592 bytes; JSON 8 and 8,120,832. No change to durable format, checksum, or any repair/replay behavior.

| Validation lane | Native CPU change across paired runs | Same-binary alias |
|---|---:|---:|
| Compact OS file | −18.4%, −15.2% | −2.7%, −8.7% |
| JSON OS file | −6.7%, +8.7% | −2.3%, +2.4% |
| Compact memory reader | −11.4%, −6.9% | +9.0%, −0.5% |
| JSON memory reader | −13.2%, −13.3% | +3.4%, −1.6% |

The byte allocation barely moves because the 1 MiB read buffer remains. Applying callbacks use unchanged bytes and allocation; timing varies in the alias too. **Hold** under the prespecified both-file gate. The retained patch remains useful for a focused hardware/storage class or as an ablation. No claim about startup or other grouped/sealed workloads.
