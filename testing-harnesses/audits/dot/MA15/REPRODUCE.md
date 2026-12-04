# MA15 reproduction

Use Go 1.27.0 linux/amd64, Python 3, Bash and a clone containing the DF32 test pin. To replay the earlier decoder composition, the clone also needs the listed audit commit; it contains MA1's original experiment diff.

    bash code/run.sh /path/to/repo /path/to/go /tmp/ma15-ab
    bash code/direct.sh /path/to/go /tmp/ma15-ab
    bash code/decoder_dependency.sh /path/to/repo /path/to/go /tmp/ma15-ab
    MA15_PICK_DIRECT=1 bash code/integration.sh /path/to/repo /path/to/go /tmp/ma15-root

The first six comparisons are measured independently against the source pin. Direct scanning compares against the label-only patch, not stock. Decoder composition uses the existing MA1 diff and compares to the new part-ref patch alone. Both auxiliary lanes preserve repeated matched cells and are not summed with standalone timings. Final interaction tests use the seven MA15 diffs, without the optional shared MA1 follow-up. Times, bytes per op and allocation counts are kept separately. No full suite or real cloud validation in this unit.
