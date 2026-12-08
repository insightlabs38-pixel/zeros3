# F25 state

Status: ACTIVE (claimed 2026-12-08T06:14:52Z). Run token d85dc64539b360a57369904408610ea4. Lease until 2026-12-08T07:24:26Z (45 min, renewed every 10-15 min; correction: the first claim commit 184af684 carried an empty Run line because the token tool was missing; this re-claim commit carries the real token and supersedes it).
Owner: F25 thread session (Duet). Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F25 only.
Parent: F24 close 50ec6ae2ac2ee6e21ce1f1a253560faa081ee832 (LIMITED, explicitly closed, lease released).
Source pin (planned): DF53 close 8d660e0d (latest closed development batch at claim). research/next at claim
5267a0af (DF54 active, provisional only). main 2ac9caba (reference only, must stay untouched).
Toolchain: go.mod pins go 1.27.0; local go is 1.24.7, so GOTOOLCHAIN fetched go1.27.0 from the official Go
proxy on first use (sumdb-verified). All builds afterwards run with GOTOOLCHAIN=go1.27.0 GOPROXY=off.

Last completed experiment: none yet.
Next step: adaptive start (read DF53 close, F24 synthesis, representation code), then baseline decomposition.
