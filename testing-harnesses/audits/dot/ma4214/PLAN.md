# MA4214: executable-phase checkpoint staged independently

MA4200 deliberately did not alter compiler phases. A compatible candidate
seals successful executable output and its log together under a separate
per-phase journal, binding path, command, environment, log SHA and binary
SHA. Require an actual refreshed executable before signing that pending
state. New receipts publish artifact hash before the final phase marker.
Resume without rerunning only when both outputs validate. Continue to reuse
matching older two-field and artifact receipts. Test real SIGKILL
between promotions, not power-loss or resume of an interrupted compile.
This is a sandbox proof on inert files only, not installed into the audit
runner and not an explanation for cloud suspension.
