# MA882: three one-pack passes sufficed, but the first two did not save disk
Pristine closed DF64, audited 16 KiB-writer source-derived datasets. Compare unchanged CDC with regular archive-policy SST selection. Each bounded pass could rewrite at most one input pack and used a 1% merit screen. All kept objects survived exact replay, deep verify and actual pruning of two historical versions per store. Physical writes are the repacker's recorded output pack bytes, and ext4 is sampled at durable pass boundaries, not peak within-call allocation.

| Family | Explicit cold disk vs matched CDC | Latest-only cold disk vs CDC | Qualifying one-pack passes | Bounded writes |
|---|---:|---:|---:|---:|
| jq | −8.9% | −6.3% | 3 | 2,803,450 B |
| nginx | −34.4% | −2.6% | 3 | 4,410,497 B |
| curl | 0% (archive policy refused) | 0% | same as CDC | same as CDC |

After two passes, jq still held 5,070,848 bytes against 3,129,344 cold CDC; nginx 7,553,024 against 6,795,264. The third yielded the saving in both. The subsequent unrestricted check did not materially improve the already bounded native endpoint. Largest single output among the admitted stores was 2,152,410 bytes from an 8,225,295-byte nginx input pack; a pack-count cap is not a byte cap. Read cost, write lifetime, within-pass peak and live-store scheduling were not measured. No changes to ZeroS3's storage or maintenance defaults.
