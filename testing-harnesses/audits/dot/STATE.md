# Audit checkpoint
- Status active; owner 5eced915-f85b-414f-b053-88a1e9284d20; heartbeat 2026-12-10T00:29:20.945Z; lease until 2026-12-10T01:14:20.945Z.
- Read-only production pin: closed DF62 `9e8b6d6d4546c9e28f7e8242ecf89af5226ab933`; DF63 remains active; locator excluded.
- [MA715](MA715/RESULT.md), [MA716](MA716/RESULT.md), and [MA717](MA717/RESULT.md): exact native warm-open/first-use measurements. Valid checkpoints pay off on this history-heavy fixture; they add allocations without history and are slower than replay on repeated in-memory listings.
- [MA719](MA719/RESULT.md)/MA720: key-only overlay sort held; no patch recommendation from its unstable native timing.
- [MA723](MA723/RESULT.md): singleton replay history capacity cut allocated bytes 62.8% on a history-heavy fixture. [MA724](MA724/RESULT.md): bounded shared-prefix comparison passed the real-name listing gate. Independent clean patch qualification in progress for both (MA725/MA726); neither merged.
- Restart: consume MA725/MA726 exit and raw logs before rerunning; compare exact producer sums, reconstruct clean patches against DF62, then exercise independently and together on native holdouts if qualified. Continue hosted analysis if the executor pauses.
