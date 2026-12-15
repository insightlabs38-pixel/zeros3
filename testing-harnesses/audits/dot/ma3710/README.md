# MA3710: narrower ZIP DEFLATE prefetch not selected

Full current-source, native ordinary/race replay matched actual compressed
ranges from Pydantic Core 2.50.2 and SQLGlot 28.0.0, including 64 KiB
controls. For up to 16 KiB compressed output and a directly available
plaintext reader, no-ahead cut median demanded plaintext by 26–44% but
raised logical reader calls from 18–29 to 30–87. A 64 KiB cap cut demand
16–36%, with 26–47 calls. The exact replay unit counts did not change.

No-ahead beat both paired stock elapsed arms in 4/20 small pairs; the
64 KiB cap did so in 4/20. Scatter allocations generally rose and the wide
control did not change demand/calls. Do not switch defaults. Reader calls
and semantic plaintext bytes are neither disk I/O nor origin GET counts.
This result does not contradict the qualified STORED range fix, which is
one-to-one and avoids cold demand without trading away DEFLATE prefetch.
