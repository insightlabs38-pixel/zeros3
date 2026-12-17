# MA4716: wide actual packed locator, sparse and denser metadata roots

Use more than 65,536 actual packed digest locations and separate
one and 1,025 live-manifest regimes. Require the direct lookup and
ordinary binary pack-usage sweep to produce identical kept pack IDs
after moving live inline metadata cold. Rotate five trials normal/race.
This isolates metadata classification before offload. It makes no
production, I/O, disk-locator or whole-maintenance throughput claim.
