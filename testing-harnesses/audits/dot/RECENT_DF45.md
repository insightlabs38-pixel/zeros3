# DF45 forward audit baseline (isolated, not a development merge)

Closed upstream: `04e574d75f2e31a0f1464b2a0b60e07f5e52aa6a`.
Frozen ancestor: `f59a37a6a703ecfe893fb522540d822336de658b`.
First restore selected through MA203 as in [RECENT_DF44.md](RECENT_DF44.md).
Then use [MA204](MA204/REPORT.md) to compose the closed upstream, frozen
ancestor and selected audit source. Raw SHA-256:
`9188ee2cf7dd0e21bdfd241368cd8d8a2a3867d09797e8d1ba24100b974282b7`.
Apply [MA204 table-only patch](MA204/patches/producer-table.patch).
Repaired combined SHA-256:
`2c2b04ccdf991cffcb339bec88a7bfa23f63e5f3b72eb8375c5ae932300b1a76`.

The DF44 ledger is deliberately untouched. A later patch starting on
this combined DF45 source will identify that chain explicitly. Refresh
and validate the producer guard before testing any later forward merge.

- **MA205** compute repeated plan-cache identity seeds once and reuse bounded native codec state. Apply MA205/patches/selected.patch after MA204 against the checked DF45 composition. Includes the official producer-table regeneration; do not transplant the table independently into a different source. Cumulative SHA-256: a395574442d3954b397fd5ece0f5da04362292c63d3b804d31529a5524578ea6.

- **MA207** bounds grouped replay buffering to the remaining replay extent. Apply MA207/patches/selected.patch after MA205. MA206 was preview only. Cumulative SHA-256: b55f3c2c330435fef9bcc17f694819bf5bc835637ad5d4dca7849bb0a34c9e5f. Official producer identity unchanged.

- **MA208** caps the default legacy replay buffer to its known remaining extent. Apply MA208/patches/selected.patch after MA207; seal and borrowed previews are not in this chain. Cumulative SHA-256: f8976ac61baa5a5674842479571ec7b778a34e245c6816d9c68a11a356138b21. Official producer identity unchanged.

- **MA209** caps the sealed journal writer's input and staged verifier buffers, preserving complete validation. Apply MA209/patches/selected.patch after MA208. Cumulative SHA-256: 50cb78f5eb00c0c4fbe1261bec7055feff97b6b86f523132594f4696042f376c. Official producer identity unchanged.

- **MA210** sizes per-worker sealed history verification scratch to declared and verified body bounds. Apply MA210/patches/selected.patch after MA209; single-file-open remains a preview. Cumulative SHA-256: ea9c6640c15c231d6469b7a28e35a4bff979d7cec7f51b5d9bea91cbd786ac5c. Official producer identity unchanged.

- **MA211** uses a 64 KiB V4 checkpoint writer, with identical publication bytes and proof. Apply MA211/patches/selected.patch after MA210; lazy/combined previews are not selected. Cumulative SHA-256: ef25b5c7aeda3b2b7ff55a504ab588e6d2a15379cfb78b11a94467108f5368d9. Official producer identity unchanged.

- **MA214** reuses the existing V4 table iterator and key scratch on LIST seeks. Apply MA214/patches/selected.patch after MA211; this is the previously unselected MA10 patch now confirmed on native directory pages. Skip budget, page interpretation and wire tokens are unchanged. Cumulative SHA-256: 2736def76229004ec582466bab55b4692d1bcfc82ec14ba0e8411dec83f68de2. Official producer identity unchanged.

- **MA215** emits one continuation token per truncated LIST response, with fixed scratch for short input and exact fallback. Apply MA215/patches/selected.patch after MA214; LIST slab and capacity are previews. Cumulative SHA-256: baee80a9c4f6bc360a6c0b6a7c462ced32d909335ccbd069333956cd09c2fcca. Official producer identity unchanged.

- **MA216** retains one quoted ETag per signed LIST response, reusing only exact adjacent matches. Apply MA216/patches/selected.patch after MA215. Timestamp and eight-slot alternatives remain previews. Cumulative SHA-256: 2d388ba146159f7446f51c367fcb1620de738d8d335bf24228ec22df481d6b93. Official producer identity unchanged.

- **MA219** avoids eager full/delta parser scratch and success-path diagnostic formatting. Apply MA219/patches/selected.patch after MA216. It uses the existing checked inventory limit and keeps original buffering. Cumulative SHA-256: 681c236c08b86ba38937e7ff287a5cbe9f43a83df119622668a62f3e5890fb76. Official producer identity unchanged.

- **MA220** extends MA171 inventory folding to verified portable bundle readers. Apply MA220/patches/selected.patch after MA219. The declared unique count only gates the bounded collector; occurrence counts and all validation remain exact. Cumulative SHA-256: 989b2782a7a83541b3048a59e4647fad0b53bdd02da431b7fd315fbc404edb7d. Official producer identity unchanged.

- **MA221** sorts large canonical bundle inventories in guarded exact first-12-bit partitions on the existing comparator order. Apply MA221/patches/selected.patch after MA220. Small, presorted and strongly skewed paths keep the incumbent. Cumulative SHA-256: b957ba9bf65d68e665d04f2eb31f1b56aa8e16756cad7011f366475023adb003. Official producer identity unchanged.
