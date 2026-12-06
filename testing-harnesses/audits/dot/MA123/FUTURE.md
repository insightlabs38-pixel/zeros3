# Follow-up

- Do not globally share packWindows across independently signed requests; it is request-owned. The 32→1 synthetic result is for overlapping work within one cache, not concurrent GETs with separate contexts.
- Keep the lazy ≤8-flight and ≤2× geometry restriction; unrestricted covered waits can introduce a larger head-of-line dependency. Current physical packing data does not establish a reliable advantage for unlimited covered waits.
- A large exact read bypass may fetch less on a one-off request, but it discards straightforward cache hits when a broad window is reread. Retain it as a comparison, not the default.
- Next LR75: measure cache block geometry/admission tradeoffs on actual charged byte spans and realistic locality traces. Default 128 KiB alignment and 1 MiB budget remain unchanged.
