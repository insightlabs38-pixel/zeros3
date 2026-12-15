# MA3437: exact imports across actual redo recovery process cuts
All 11 abrupt import process terminations passed in normal and race
against stamped MA3433 engine `0487adfbea3528bb1323767768f022fbbb5acd7e`,
reconstructed from its published patch. Tests verify acknowledged
content, actual journal redo and subsequent owner reopen. This is
additional to the earlier read-order oracle and torn-image controls.
No power-loss or hardware-barrier claim.
