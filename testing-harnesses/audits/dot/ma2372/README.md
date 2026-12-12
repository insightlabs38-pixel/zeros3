# MA2372: signed cross-store sidecar admission pressure

Two separately stored and offloaded native packs sets per real fixture. Prewarm signed 4 KiB on one store and size its parsed-index cap by the actual charged directories. Pass whole native reads through the second store, with the proven early whole-prefetch guard held constant in all arms. Compare keeping dictionary-only misses resident versus returning a validated directory without admission; verify exact signed output. Observe preserved hot metadata on return and the cost when the formerly whole store switches to 4 KiB. This is an intentionally pressurized cap test, not evidence to change the default.

## Result

12,240 measured requests (plus 192 calibration requests) returned exact signed bytes/status. Each fixture's deliberately one-directory budget (38,600 or 30,582 charged bytes) reproduced the symmetrical tradeoff. Bypass kept the first store's index and eliminated one returning parse; if the second store instead switched to short reads, bypass added that parse. Return CPU stayed near or inside stock variation and throughput was not improved consistently. This confirms the pressure mechanism on actual signed stores, not how often real stores operate this close to a parsed index cap. Do not select an unconditional dictionary admission change.
