# MA3445: keep historical DF103 recovery below the owner cap
The legacy profile was gathering all later DF104/105 stages too,
exceeding its 1,024-file cap. Its recovery and launcher now end before
the MA3382 owner transition. Status verifies the first/last DF103
stages and never hydrates or runs anything. The current DF104/105 and
older DF99/100 planning receipts were identical before and after.
This is a profile-scope correction, not a rerun or a claim of fresh
qualification on any older owner.
