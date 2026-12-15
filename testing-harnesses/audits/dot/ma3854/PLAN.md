# MA3854: standalone bounded executable exception-window guard
MA3824's smaller guard avoided most map probes with protected targets
unchanged, compared to the more complex cursor. Keep a sorted serving
hint only if a parsed table has <=16 exceptions, and charge those bytes.
Use the original map if the hint is unavailable; only skip probing when
the exact possible operand window cannot contain any exception.
Original table encoding, target interpretation, validation, and pointer
replay are untouched. Verify actual compiler and PE bytes with/without
the hint, authentic executable lifecycle, the original producer rule,
race, both Linux builds and exact patch inverse. No broad speed claim.
