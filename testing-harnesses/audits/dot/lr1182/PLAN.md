# LR1182: ablate full-value validation in the receiver experiment

LR1176 rejected the direct v1-compatible UnmarshalRead substitution.
Go 1.27.0's encoding/json/v2 unmarshalDecode calls the syntax decoder's
CheckNextValue with ReportErrorsWithLegacySemantics, meaning a reader
needs the entire value before typed decoding begins. The input refill
path may then grow beyond its usual 4 KiB. Independently ablate that
single published option, retain v1 matching and syntax policy, and hold
the accepted/rejected semantic controls fixed. Measure small and wide
again, keeping duplicate buffered controls. Compare actual error types
on rejected examples rather than calling the option drop equivalent.

An improvement can only explain the cause or be an experimental option,
not replace v1 reader semantics in the signed path. Retry, bounded read,
exact acceptance, and user-facing compatibility require separate tests.
