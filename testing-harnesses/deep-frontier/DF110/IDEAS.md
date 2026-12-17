# DF110 ideas (future, not assigned work)

- ZN7 small-read latency: a 4 KiB read decodes its whole window per request (2.0 ms; repeated requests do not share
  decoded windows because the window cache lives in the per-request body). A store-level verified decoded-window
  cache keyed by container window (like B9's `s.win`) would serve repeated and nearby ranges.
- Base-less ZN7 for the newest BF16 version: its order-0 entropy is 0.67 of raw against 0.78 for Huffman-only
  DEFLATE (held-out SmolLM2); the newest version stays CDC for read speed, so this only pays in archive profiles.
- Skip the ZN7 dry encode when the policy's read budget cannot admit any container (the `hot` profile spends about
  7 s CPU per 112 MB pricing options it then rejects); needs a sound lower bound on ZN7 read cost from the read model.
- Training checkpoints stored under distinct keys (`step-N/model.safetensors`) are each their key's newest version,
  so the default order never delta-encodes them (ZN7 included). Key-independent history detection is admission
  policy (DF116).
- Online ingest writes packs raw; numeric files' newest versions stay raw in the hot tier unless maintenance recodes
  them. Entropy-coded ingest for model-shaped objects is a pack/ingest policy question (DF116).
