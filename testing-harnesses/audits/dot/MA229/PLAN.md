# MA229 active: decouple raw page ownership from cache residency

Start from exact selected MA227 e942567b869dd8c1da4c660593841f67be33feb3a0b88d6d5473fb0382b7c4b8.
The walker never retains raw parent bytes when it descends; decoded
keys, UUIDs, tags, content types and child fields must own their
inputs. Prove ownership by poisoning complete source page buffers.
All paths still open, bound and verify every page.

220 measured native catalogs: 175 synthetic and 45 authentic-tree
walks. Five arms: stock, unconditional raw scratch, stack hex path,
both, duplicate stock. Exact summaries and diagnostic parity. Scratch
reduces Git-tree cumulative heap 12.13 to 9.89 MB. In the synthetic
mixed/shift holdouts: 184.04 to 146.74 MB and 177.37 to 141.68 MB.
Stack hex path is negligible; retain as preview only. Proceed with
scratch-only qualification. Ownership held over 248 native pages.
