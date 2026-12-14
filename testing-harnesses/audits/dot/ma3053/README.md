# MA3053 · Confirmed multi-frame allocation gain; hold the broad arm

The follow-up forced at least 16 frames (roughly 64 in the tighter
geometry), rather than allowing one giant literal frame. Reserving once
reduced cumulative allocation 26–57%, all 40 paired measurements.
All eight output/ref/layout comparisons and 768 decoded sampled ranges
were exact. Keep the original implementation for now: the median CPU
rose 17% in one 64 KiB compressed-release control (8% A/A), despite
lower allocation and mixed wall time. MA3058 removes the extra
payload-length walk and tests two new release holdouts.

The range model separately counted header plus intersecting payloads.
For the compressed 4 MiB inputs the 64 KiB framing reduced modeled
p95 input from 4.19 MB to 132 KB with about 690 B more envelope.
The two unpacked inputs added 5.6–6.6% envelope bytes but reduced
modeled p95 input 21–26×. This special all-literal geometry is not a
signed GET latency measurement or a recommendation to change framing.
