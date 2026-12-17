The checked stripped ordinary binary passed all five groups and is
independently verified. The focused native race compile failed before
tests when Go's linker could not map its output on scratch. Keep the
matched normal executable and all five matching ordinary groups. Recover
known closed scratch fixtures losslessly before retrying only the race
lane and the unbuilt Linux cross outputs, then verify exact inverse.
This is a runner pressure limit, not a signed-runtime failure.
