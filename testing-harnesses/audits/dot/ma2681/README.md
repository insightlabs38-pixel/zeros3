# MA2681: interop with real dense and pre-projection binaries

The last commit before the FB16 projection change is
`6762d03be4bd96922dec9a9944251932a2731427`; its actual engine blob
`26d4845f8fcf95fcc08a7be1edf800038a39836a` has no projection endpoint.
Build that exact source and run the existing signed old-peer test.
The newer client falls back correctly and the old process serves the
exact SHA-256 of the replicated object.

The second executable is MA2676's dense-projection build, engine
`54f01f573f2c01c3208f668510d04d474c40e26a`, with projection enabled.
Run MA2680's sparse source client against that dense destination:
20 initial per-object publications, 0 for equal roots, then exactly 2
after one overwrite and one insertion. Every signed destination body
matches. Both peer processes use loopback; neither test uses an HTTP
mock for the destination. The race detector instruments the new test
package, not the two separately built old/dense executables.

Native launcher and logs included. No production change; this is proof
for the MA2674 + MA2680 wire-compatible projection candidate.
