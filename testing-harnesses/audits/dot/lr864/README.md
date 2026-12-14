# LR864 — membership binding for a paused scrub

Read [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
§3.3 and [NuKV-Core operational lessons, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-ahn.pdf)
§3.2. ACOS separately checks object integrity and sealed-container
integrity. NuKV binds a snapshot to specific sequence state before
publication. The transferable distinction is stable coverage versus
verifying individual bytes; neither paper supplies a drop-in scrub cursor.

ZeroS3's current cursor is an inventory position, not a proof of an entire
changing cohort. In 896 synthetic single-cut cases with stable logical
identity, ordinary resume accepts new earlier packs without visiting
them. A strict full-list hash avoids that but refuses safe suffix-only
changes. A scanned-prefix hash permits suffix insertions and retirements,
while failing closed for a changed prefix (even harmless deletions).
128 multi-cut passes checked 1,389 boundaries against independent exact
sets without requiring an unbounded ledger.

Hold production policy. Prefix hashing does not prove a linearizable
inventory, current media health or remote provenance. Under the CLI's
shared store lock, new writers may still publish; a production design
would need explicit snapshot semantics and a measured enumerate/hash cost.
Test actual native continuation across ordinary publication separately,
and keep all existing body proofs. Do not treat the earlier cursor
semantics as a confidentiality vulnerability.
