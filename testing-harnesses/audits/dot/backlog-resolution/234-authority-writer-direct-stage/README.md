# Full-piece synchronous writer borrowing

**Held mixed reference (MA45-IDEA-01)** on exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d (engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a). No native patch.

Actual native window encoder emitted streams for real ZeroS3 source versions, different compressed ext4 images and ripgrep releases. Every Write and alignment event was forwarded to the actual native planning writer; exact piece SHA/order verified against an uninstrumented second run. Potential full-copy elimination by an initially empty piece was 0% for source, 80–98% for gzip, 65–95% for ELF (segmented/coded vs legacy). The fact that a piece is eligible does not imply removing the copy dominates storage latency.

A reference replay borrows full caller slices only for synchronous CAS staging/hash; partial/unaligned writes retain ordinary writer handling and any attempted failed piece is copied into owned storage. Sink path untouched. Coded native event sequences, exact piece identities, staged bytes read and SHA checked, and native reopen verified. Three rotated fresh-store and warm dedup trials. Error checks preserve consumed count, buffer contents after input mutation and sticky errors at empty/13-byte/almost-full occupancy.

| Actual staged stream | Cold ms stock/direct | Warm dedup ms stock/direct | Cold allocated bytes stock/direct |
|---|---:|---:|---:|
| Gzip 22.0MB | 486.89 / 430.22 | 21.51 / 19.85 | 3729056 / 3724512 |
| ELF 1.96MB | 61.91 / 65.56 | 2.24 / 2.15 | 486744 / 486712 |

A plausible gain for the larger incompressible stream (12% cold, 8% warm), but not for ELF cold and no meaningful allocation improvement; actual encoder costs are excluded. More promising physical pack staging (236) should be prioritized over this marginal copy change. If future profiling confirms copy CPU on the native large-loose path, retain reference for reuse. No altered writer/default, no sink-borrowing claim.

Go1.27 GOMAXPROCS=2; exact owner + two test sources, set ZEROS3_BACKLOG_234_ROOT to reference fixture root. Run TestBacklogWriter234Widths, TestBacklogWriter234Staging and TestBacklogWriter234PartialFailure.
