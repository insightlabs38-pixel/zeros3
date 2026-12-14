# MA2900 — Charge the shorter authority-miss path to signed GET

MA2895's exact alternate legacy path improved the native internal
miss lane, without caching absence or skipping refresh. Test full
in-process signed 4 KiB ranges on DF91 with active grouped hits,
legacy hits and existing CDC-only objects. Reuse deterministic
signed requests with no body, charge serving not client-side
signing, and require every byte of every response exact. Test
ordinary warm ext4, not cold or a networked deployment.
