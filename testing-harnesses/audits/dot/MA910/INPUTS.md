# CAR data controls
These are ZeroS3-generated CAR envelopes with deterministic section lengths and exact byte sequences from two distinct public release archives. They are not third-party CAR files, and no network latency is modeled.
- curl 8.17.0: https://codeload.github.com/curl/curl/tar.gz/refs/tags/curl-8_17_0 (tag commit 400fffa90f30c7a2dc762fa33009d24851bd2016).
- nginx 1.29.4: https://codeload.github.com/nginx/nginx/tar.gz/refs/tags/release-1.29.4 (tag commit c70457482c4223b6fd9adc3caa6a302163e6030d).
Place the exact input archives in ma849/archives as shown in the runner. SHA-256 must match before replay. Do not silently use a different codeload serialization.
