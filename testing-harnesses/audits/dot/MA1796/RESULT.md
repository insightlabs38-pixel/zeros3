# MA1796: exact bounded native repack plans

On 192 actual maintenance-sealed DF79 packs, compare the existing ranking and bounded heap in native dry-run for five caps (1, 8, 16, 32, unlimited). The entire reports match, including exact selected pack order and ties. Apply the bounded 8-pack case to the exclusively owned scratch fixture; exactly 8 packs removed, 184 deferred; all 164 signed survivor ranges matched after reopen. This fixture tests fully dead packs on application; the MA1797 clean qualification separately applies partially live replacements.

Reproduce after applying the MA1795 generator to a disposable pinned root and adding this test: `go test -short -v -count=1 -run '^TestMA1796BoundedRepackNative$'` with **GOTMPDIR** on ext4.
