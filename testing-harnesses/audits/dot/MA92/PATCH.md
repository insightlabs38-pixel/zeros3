# Patch manifest

- Tested base: DF41 close commit 0b19341d42fc7d41d35b5f1b88e9794040a7d427 (actual source 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187).
- qualified-df41.patch SHA256 3e9447570b511ac0e5bfb0db634c42bab68bcdf9b233d665ad266b4dd11cd4e3; reconstructed qualified source bc04c051a9621a17557b49520086b6ed7359345ea9df6118d2412b7b48dd62d7.
- Targets: repPQdecodePlain, repPQencodePlain, repPQbyteSplit, repPQdecodePage, repPQencodeLevels, repPQencodeValues, typed hybrid source/sink, ALP diagnostic. No format or dependency change. Applies directly to DF41, not assumed to apply cleanly on top of every independent audit patch. Ship only after validating on development head.
- Zero-fuzz git apply --check and patched bytes confirmed separately. Go vet and release single-file build succeeded; execution receipts under raw. Nothing applied to repository engine file on publication branch.
