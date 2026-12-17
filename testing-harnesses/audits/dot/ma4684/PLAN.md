# MA4684: measured retention for exact Go namespace reply bodies

Run LR1146's follow-up under Go with the exact DF121 wire DTO declarations.
Rotate typed/encoded/typed, forcing a collection before and after the 256-run
fixture. Include Unicode, HTML-escape, punctuation, and mixed error controls.
Measure actual retained Go heap and setup/replay allocations separately.
The fixture does not alter the server or make claims about load, request
frequency, real idle retention, restart durability or signed wire behavior.
