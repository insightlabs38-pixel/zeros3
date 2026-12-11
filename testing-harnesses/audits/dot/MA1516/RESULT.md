# MA1516: short-window compressibility proxies miss exact long repeats

Verify the complete native encoder output on 432 fair-length records built from pinned Go and curl text, Git and FFmpeg archives, and controlled mixed-position and repeated-window compositions. Compare a 16 KiB prefix against two 8 KiB windows, four 4 KiB windows, and an entropy summary over four windows. All probes use exactly 16 KiB of already available input; the experiment does not propose partial verification or claim file I/O savings.

| Proxy at 25% record saving | False accepts | False rejects | Mean absolute fraction error |
|---|---:|---:|---:|
| Prefix | 137 | 72 | 0.265 |
| Two windows | 210 | 72 | 0.232 |
| Four windows | 49 | 77 | 0.167 |
| Zero-order entropy | 0 | 78 | 0.237 |

Four windows correct much of the front-loaded-text bias. None of these probes discovered **any** of the 72 repeated high-entropy window controls, even though the full encoder saved 77.5% on average. These deliberately hard records are synthetic; that rate is not a production prevalence estimate. Treat both slice compression and entropy-only rejection as unsafe predictors of the full lossless result. Keep the verified complete-record screen.

Next check whether the existing cold LZRC entropy gate actually loses storage after pricing its independent DEFLATE fallback, not just whether a forced LZRC run finds a match. Reproduce with the supplied test, the pinned engine, the LR508 curl sample and MA1510 Git/FFmpeg archives.
