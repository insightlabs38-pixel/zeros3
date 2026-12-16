# MA4468: genuine large Bloom gaps reach external whole components
Two DuckDB 40k-row wide telemetry fixtures, each with 40 real Bloom
filters. Both signed Parquet representation paths delivered 80 exact
ranges and an exact whole object, ordinary/race. Dispersed filters
occupied one 524,944-byte framing member; clustered filters shared a
299,657-byte member. Counting each filter as an independent cold member
lookup gives 20,997,760 and 11,986,280 bytes of potential whole-frame
demand, respectively. That is geometry, not backend or hot-cache bytes.
Unlike MA4464's small inline fixtures, this motivates a guarded producer
experiment. MA4470 counts actual source reads, with authenticated
independent parts and exactly the same reconstructed Parquet bytes.
