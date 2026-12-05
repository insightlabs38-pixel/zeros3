# ZeroS3 Dot research state

- MA59 ACTIVE, owner 399af230379ff54117d3921860eab6cf, lease through 2026-12-05T12:54:13Z.
- MA58 closed 6210373d3f8c8d12b711c29bf727aba3e630fd9c. DF40 is still active at fa57fbe5e; closed pin DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. Duet F21 is unrelated. Read-only refs in MA59/raw/refs-claim.txt.
- Stock native local-read recovery test observed two missing options after the read recovered, on one and four planner workers. Fix and qualifications underway.
- Next: separate generation timing and ordered tuple repeats, test window-index lifetime/forced collections, and verify the recovery patch. See MA59/PLAN.md.
