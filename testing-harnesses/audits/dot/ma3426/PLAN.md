# MA3426: price the extra busy-debt checkpoint with real metadata
The MA3406 notice/recheck witness used an almost empty live namespace.
Keep the multipart trigger in both arms, use actual 16 MiB debt and
thousands of live keys, then account for the extra serialized checkpoint
bytes, release-to-settle time and warm shared reopens under a quiet
post-burst workload. Preserve exact signed contents, multipart state
and later owner recovery. No unmeasured device write amplification or
steady-throughput claim. Prefer no policy change if replay savings are
not worth the additional checkpoint on this fuller floor control.
