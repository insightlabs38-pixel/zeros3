# MA1566: separate two range-coder arithmetic hypotheses

Test-only exact decoder clones. One uses a 32-bit borrow
intrinsic for regular and matched literal arithmetic. Another
uses branch-free subtraction for direct distance bits. Third
combines them. All original input bounds and adaptive update
operations remain unchanged. Seven valid release/preset/control
streams decode exactly with identical final probability state.

Borrow-only was mixed. Direct-distance was more promising but
still varied: four real cells improved 3–20% in paired median,
two curl lanes lost 1–3%, and the combined arm did not consistently
bring the gains together. [MA1568](../MA1568/RESULT.md) carries
direct bits to independent source and binary holdouts before
any implementation recommendation.
