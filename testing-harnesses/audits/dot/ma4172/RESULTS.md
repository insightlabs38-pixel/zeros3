# MA4172: smaller ZN7 decode windows drive the cold-read gain

Same real Pythia/OLMo archive history and Smol negative selection as MA4156,
all caches explicitly disabled. Signed latest and verified archived outputs
exact. A physical piece-only comparison must have **identical encoded
container SHA and byte length**. Logical window change is priced through
the same encoder as publication. Side counters attribute full packed record
payload to verified container IDs or other source bytes (predominantly bases
and metadata); do not equate those counters to physical device reads.

| Historical fixture, 12×4KiB | 64K-element / 32KiB pieces | 8KiB pieces alone | 16K elements alone | both |
|---|---:|---:|---:|---:|
| Pythia packed bytes / read calls | 6.886MB / 115 | 6.216MB / 204 | 3.834MB / 68 | 3.212MB / 94 |
| OLMo packed bytes / read calls | 7.211MB / 156 | 6.411MB / 331 | 3.554MB / 79 | 2.817MB / 121 |

The 16K-element window alone cuts 44–51% of cold small-range pack input
and 41–49% of calls; most of its saving was outside container payload.
8KiB pieces leave other source bytes exact and reduce container payload,
but split reads much further. On 512KiB requests, combined lowers bytes
but raises calls 221→384 Pythia / 336→661 OLMo; the window alone cuts
both. Whole reads stay effectively byte-flat with window-only and same call
counts. The combined arm remains 2.5–2.7× CDC on cold 4KiB cases.

Net allocated footprint with window-only changes +4096 B Pythia /
−4096 B OLMo, with admission unchanged. Smol still offers alternatives
but selects none. No fleet speed claim. Retain the window-only follow-up;
hold a smaller physical piece default. The inherited-control refusal is
preserved separately; none of its partial rows were used as a receipt.

180 actual request rows and all encoded container identities matched
ordinary/race; verified-cache hits were zero throughout.
