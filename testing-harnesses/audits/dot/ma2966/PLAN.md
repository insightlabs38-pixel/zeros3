# MA2966 · Recheck two-pass economics after making both writers cheaper

The 49% scratch and 31% validation improvements can move the
memory-limit crossover; the original bounded-vs-retained ratio
must not survive by assumption. Compare bounded to retained only
after enabling validation-only and call-local output scratch in
both arms. Match MA2958's 16,384 many-piece native legacy objects,
64 MiB and 3 GiB Go soft limits and signed/ext4 controls. Report
wall, CPU, GC cycles and sampled live delta separately. This is
a workload- and limit-specific tuned comparison, not new default
behavior or a hard RSS guarantee. Run after MA2965 qualification.
