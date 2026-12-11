# MA1158: owner-only counting stabilized the existing DF70 check

Pristine closed DF69/70 showed 4/16 isolated ordinary failures in MA1156; this narrow variant passed **16/16 ordinary and 8/8 race** repetitions of the same unmodified test. It preserves native verified data reads and exact byte comparisons along with logical piece work and shared-cache counters. A speculative hit still serves inline. An initial miss is now counted by whichever reader owns the request-local flight, instead of counting a speculative miss and possibly the foreground's later probe as well.

This is a functional result, not a performance conclusion. Cold work may take an extra shared-cache lookup; MA1159 measures that and MA1161 gates a standalone artifact. The unrelated typed metadata port stays held until MA1162 validates the two changes together. No format or validation change and no deployed policy change. Corrected lookups can shift feedback timing; LR434 models that boundary separately.
