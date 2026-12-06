# LR68 active after primary-source and prototype checkpoint

- Six directly verified full works, five from 2026. Fixed 4/8-byte slots with exact overflow, ragged minimal prefixes, adaptive second-nibble routing, stock geometry, memory accounting and exact Get/Put proof code preserved here.
- Core invariant: at k0 every key has required prefix storage. At each later narrowing step only a non-singleton interval can persist, so every surviving key has a stored prefix byte at that position. An ambiguous duplicate (width 33) retains all 32 bytes. A hot-path miss still uses exact interval narrowing.
- Synthetic and actual CLR directory replay are active. Next capture ordered native Put references separately from generated timing inputs; measure large pressure and exact peak/build behavior before deciding preferred selection.
