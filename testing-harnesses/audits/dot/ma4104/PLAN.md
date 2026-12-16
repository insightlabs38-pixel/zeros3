# MA4104: explain Pythia's actual post-reclaim expansion

In the existing unforced MA4076 normal lane, the Pythia F32
checkpoint slices selected two non-ZN7 transitions and went from
1,445,888 B CDC to 2,076,672 B allocated after exclusive
GC/repack/compaction. Smol and OLMo had no transitions. Discriminate
an intended mixed-profile read tradeoff from underpriced closure,
persistent metadata, physically retained CDC, and pack/layout effects.
Compare mixed, archive, the same mixed weights with existing joint
placement pricing, and individual representation/delta ablations.
Log quoted plan and applied kind, exact file-component allocation,
and verified archived/direct and current signed bytes.
The mixed search accepts positive modeled read costs while the archive
profile also guards non-increasing modeled retained bytes; hold all other
serving knobs fixed in that ablation. Ordinary mixed prices pack-writer
closure bytes; JointPlacement additionally prices projected block and
pack grouping. It is a comparison arm, not a requested default.
No field or policy change. Do not call this a planner bug until
the actual priced dimensions and physical cause are identified.
