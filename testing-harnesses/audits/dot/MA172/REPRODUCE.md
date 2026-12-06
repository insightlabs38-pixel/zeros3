# Reproduce MA172

Go 1.27, selected MA171 source SHA-256
0d844c04e43c2636914e085300e951b233a49d41d573d19c198261f1a09522c8.
Apply patches/selected.patch or generate with code/gen.py BASE | gofmt.
Expected SHA-256:
68d8f48863d16f59c81ccce6ee55fadc6a66c4c8819e4ff66c0c3db582649fcb.

For matched measurement copy the selected source as zeros3.go, add
package variable testBaseScratch172 = true and insert
if !testBaseScratch172 { h = nil } at the top of checkBaseRefH172.
Add code/panel_test.go and LR108/code/put_test.go to a minimal module.
Run TestMA172ActualPaths on pinned P2/P4. Mode 0 is the original
proof path with nil handle; mode 1 uses the operation workspace.
Background compile pressure can affect timings. File verifier and
idempotent import exercise real locks and shared/owned Store opens.
For qualification add virtual_test.go to the full native module with
the selected source and original suite; run ^Test(BundleDelta|MA172).
