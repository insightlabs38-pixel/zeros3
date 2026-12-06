# MA145 qualification
- Native: 10 focused ordinary passes, 14 targeted race passes (seven repeated twice). Includes concurrent verify with ordinary writes, seal/read convergence, actual corrupt media fallback, independent publication-wait parity, authoritative-looking but same-format missing/invalid checks, and whole-object digest cases. Native repack crash cases completed under ordinary build. No race warning.
- Four authenticated loopback deep Verify reports (two per arm) on eight offloaded pack stubs and 135 chunk rows had exactly the same report digest. No production remote service.
- Standalone Go source build and go vet passed. No full suite. See REPRODUCE.md, native and race logs, and exact selected source / candidate diff hashes.
