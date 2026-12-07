# Exact DF47 audit overlays

- Closed project commit: 7c4bd2447118b2b93a13da7f05a547a4d17e5515.
- Raw project zeros3.go SHA-256: 470f6612c0fcc1ef38f19cd246567481fe62288344d4965e71a424d1b7947e10.
- MA288 selected reconciled audit SHA-256: 19baf36cd93989ae4025d8afaa05af2588d1368ad2dfced52b10ab16b78e6786. Start from the raw project engine, then join all nine MA288 patch pieces in natural lexical order, verify the joined digest and apply it. See [MA288](MA288/README.md) and [the DF46 predecessor trail](RECENT_DF46.md).
- This overlay includes the selected chain through MA286. No LR168 cohort-proof or LR169 sparse-extent prototype is enabled. Trace individual patches in the older journal; do not apply them again on top of the joined patch.
