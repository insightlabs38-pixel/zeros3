# MA3800: request-local executable read scratch proof

Actual compiler and PE replay preserved original whole and clipped
bytes, exact ReaderAt and Write geometry, controlled read failure and
independent concurrent scratch under race. No changes to body reads
or check coverage.

Median bytes allocated: whole compiler 28.36 MB to 4.28 MB; wide late
compiler 4.26 MB to 1.06 MB; whole PE 1.82 MB to 0.69 MB; wide PE
1.23 MB to 0.54 MB. The sparse traces allocated exactly the same
volumes; the median sparse PE elapsed was worse (1/5 wins).
Keep the clean follow-up restricted to wide requests (MA3828).
No physical-I/O, throughput, or retained-cache memory claim.
