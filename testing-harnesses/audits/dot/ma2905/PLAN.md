# MA2905 · Don't price older memberships for frames that cannot retain a tomb

The current native compactor asks whether an older generation exists
outside the victim set before it knows whether the frame decides its
digest or is a tomb. Superseded frames and deciding record frames
never use the answer. Hoist no locks and do not change winner lookup,
legacy unlink, damage scanning, append, sync or tomb rules. Compare
just the lazy history probe with MA2893 scratch enabled on both arms.

Require byte-identical real 24,000-record grouped compaction with
ordinary retired pin histories; preserve exact reports, physical
group tree and signed ranges. No reclamation or storage gain is
possible, only less maintenance CPU. If timing is inconclusive, look
at wide duplicate histories and peer wait before selecting a patch.
