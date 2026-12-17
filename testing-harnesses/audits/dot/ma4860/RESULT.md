# MA4860: already-known length helps the real larger describe response
A real 512 MiB logical object streamed through the normal ingest and
CDC pipeline from a repeating 256 KiB block. The signed HTTP/2 describe
contained 8,193 ordered chunk references and 762,296 exact bytes.
A 2 MiB object gave a 3,412-byte unchanged small control. Both ordinary
and race checked exact response bytes, size, protocol and expected
declared-versus-unknown header. No changes to negotiation.

| Wide lane | Allocation MB A / known / B | CPU ms A / known / B | Wall ms A / known / B | Allocation / CPU / wall wins vs both |
|---|---:|---:|---:|---:|
| Ordinary | 8.997 / 7.948 / 8.997 | 11.307 / 10.261 / 9.973 | 7.673 / 7.884 / 7.653 | 5/5 / 3/5 / 3/5 |
| Race | 8.998 / 7.954 / 8.998 | 68.719 / 68.507 / 77.584 | 58.014 / 57.955 / 65.926 | 3/5 / 3/5 / 2/5 |

The remaining 1.05 MB allocation delta matches the existing reader's
doubling/concat geometry (1,048,063 nominal bytes at this wire size).
CPU and elapsed vary, and small control variance also appears; no
latency recommendation. A narrow clean carry for already-buffered wide
object descriptors is justified as an allocation reduction, not a
blanket peer or S3 header policy. MA4854 covers the low client bound
sentinel; that test does not imply identical error detail.
