# MA3682: cold ZIP directory parse without unused skeleton tables

ZIP directory validation parses every compressed entry's
skeleton to check its stream size, unit count and plaintext
coverage. A cold request for one raw header or one entry
does not use the other parsed tables. Use the same parser
and validations with an optional summary target, omitting
Block/Unit table allocation only for count-only directory
checks. Test separate exact unit-slice pre-sizing for
large entries. Include real cold directory allocation, warm
control, exact ranges, and syntax/error parity. Keep the
format and all code-length, footer and proof checks intact.

Run compile and execution as separate resumable native
phases. The compiler may use four cores; both timed arms
still use two. Reuse only exact matching executable and
phase fingerprints. This is interruption hardening, not
a measured compiler speed claim.
