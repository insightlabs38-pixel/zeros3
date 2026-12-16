# MA4428: real pack ordering cache holdout
Guarded ordered-slot arm reviewed against exact old filtering on 280
actual independently sealed packs, the appended 281st, physical tier
move and cold reopen. Each arm still checks current known-at-T0 and
already-chosen inputs. Warm candidate actually reused the saved ordering.
All signed objects unchanged, ordinary/race. Same engine file with
provisional ordering helper; MA4430 qualifies the clean full caller.
