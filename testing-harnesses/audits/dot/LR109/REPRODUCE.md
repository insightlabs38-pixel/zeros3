# Reproduce LR109

Go 1.27, selected MA171 source SHA-256
0d844c04e43c2636914e085300e951b233a49d41d573d19c198261f1a09522c8.
Run code/gen.py BASE | gofmt in a scratch module and save as zeros3.go.
Add panel_test.go, compare_test.go and LR108/code/put_test.go.
Run TestLR109ThinProof pinned to P2/P4, match GOMAXPROCS and summarize
with code/summarize.py. Mode 0 is original, 1 is owned returning
workspace, 2 is discard plus verified length, 3 combines 1/2.
Panels report exact codec counts and separate pure proof from the
full native changes-only reader. False layouts cannot qualify.
To run TestLR109NativeVirtualExactLength, add the generated engine
and compare/virtual tests to the full native suite, without wrappers.

Native P2/P4 and physical race panel passed; virtual fallback qualified in the full native ordinary build.
