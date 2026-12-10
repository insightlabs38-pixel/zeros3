# MA1153: port the complete projected-metadata/trailer alternative to DF69/70

After the independent exact MA1150 qualification, derive the existing MA1125 source diff from its historical DF65/66 base and apply it to the newly integrated **read-only** DF69/70 source from MA1152, then apply only the MA1150 trailer projection. Remove generated producer hunks only, with explicit assertions on their contents, and regenerate against the latest tree. The MA1125 portion already applied at zero fuzz in the recorded dry run. Do not apply this standalone output on top of any earlier metadata artifact.

On the new source, demand both native nonuniform SST and exact six-recipe signed pressure checks, DF69 replay/DF70 prefetch controls, strict producer and race, exact zero-fuzz reconstruction, and record key changes (if any). If keys changed, treat transition quantification as a separate check. Nothing is written on the research or production branches and no default is chosen.
