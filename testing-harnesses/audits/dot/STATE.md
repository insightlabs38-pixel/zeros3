# ZeroS3 Dot research state

- MA78 closed EFFECTIVE, 2026-12-05T19:45:58Z, closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b contiguous lines 112661–114297. Exact verified reuse for nested windows, dependency/aux acquisition, packed row gathering, direct range body cache and native directory serialization.
- Eight scoped race and eleven ordinary native tests, standalone build/vet and paired exact comparisons passed. Main production file unchanged; all patches under audit/dot.
- Prior LR47 5b85edc6bcfe76a985c9a01f85b822d8425d15a4. Next MA79 starts 114298 at authZN7Info on DF40 if no newer explicit close. Next reconcile DF41 active changes and study real admission/factor-count paths. No lease claimed.
