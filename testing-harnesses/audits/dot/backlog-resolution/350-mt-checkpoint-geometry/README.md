# 350: MT checkpoint spacing
F42/DF133 follow-up. Python stdlib independent public seed 5489, 16 MiB exact output and SHA256. A test-only switch replaces fixed native 210 twists (524160 bytes) with 32/64/840/2100, existing checkpoint generation and native range decoder. Full decode compared byte-for-byte and all 128 separately generated 4/64 KiB ranges verified per arm, actual native stagePack component bytes. No production format change; current spacing is implicit in wire semantics and cannot be changed globally while preserving old archive readability. Reproduce by applying test-reference.patch to exact owner DF147 zeros3.go, running python-oracle.py and setting ZEROS3_BACKLOG_MT350_ROOT to the generated fixture directory.
| twists | actual checkpoint pack bytes | 128 x4KiB wall | 128 x64KiB wall |
|---:|---:|---:|---:|
|32|525192|7.28ms|15.57ms|
|64|262636|9.57ms|20.70ms|
|210 (native)|80088|29.13ms|52.89ms|
|840|20116|262.93ms|169.08ms|
|2100|7636|338.27ms|308.33ms|
Single host timing, no robust end-to-end latency claim. Strong storage versus cold regeneration tradeoff; variable checkpoint intervals require explicit versioned geometry. Alternative polynomial jump-ahead: Haramoto et al., https://www.math.sci.hiroshima-u.ac.jp/m-mat/MT/ARTICLES/jumpf2-printed.pdf , arithmetic and setup price not tested here. Hold; existing exact restart path unchanged.
