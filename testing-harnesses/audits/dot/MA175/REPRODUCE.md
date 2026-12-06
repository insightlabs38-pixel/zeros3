# Reproduce MA175

Go 1.27. Use the MA174 preview, SHA-256
0f642ea13a19e5c37bbd199e1a2c17b37c436676e6b815fb7f4a9e68e8f75ed0.
Apply patches/metadata-transport-preview.patch or concatenate the base
and code/metatransport.go.fixture and gofmt. No default or CLI wiring.
Add code/panel_test.go, code/bounds_test.go and LR108's put_test.go in
a minimal module. Set LR110_CORPUS to the digest-verified release
acquisition. Run TestMA175; modes 0/1 use fresh fast/default inflation,
2 is gzip, 3 fast with request-scoped inflater reuse. P2 initial uses
the two archived first fixtures and modes 0–2. P4 includes mode 3 and
pipe receipt. Targeted race repeats jq-tree, jq-gzip, Litestream-tree
and transport boundary cases with final proof checks.

Exact transport-preview source SHA-256:
757031119f828c1c8dffdfd91fb95ae80077d53598a718758279eb08908d0288.
