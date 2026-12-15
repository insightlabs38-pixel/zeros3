#!/bin/bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
ref='8abd435bc9c422afa7751409c783189e2e594205'
d="$(mktemp -d /tmp/zeros3-df103-cold.XXXXXX)"
trap 'rm -rf "$d"' EXIT
cd "$d"
mkdir -p run-tools recovery-pack-audit
curl -fsSL --retry 2 'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/8abd435bc9c422afa7751409c783189e2e594205/testing-harnesses/audits/dot/run-tools/recover-df9798.py' -o 'run-tools/recover-df9798.py'; test "$(git hash-object 'run-tools/recover-df9798.py')" = '41dfcec35f5c6994e9db3bb29e429f6d188323db'
curl -fsSL --retry 2 'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/8abd435bc9c422afa7751409c783189e2e594205/testing-harnesses/audits/dot/recovery-pack-audit/df9798-minimum.json' -o 'recovery-pack-audit/df9798-minimum.json'; test "$(git hash-object 'recovery-pack-audit/df9798-minimum.json')" = 'afdde25bc3afb15fbf7e71fe262e76683a61ebab'
curl -fsSL --retry 2 'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/8abd435bc9c422afa7751409c783189e2e594205/testing-harnesses/audits/dot/recovery-pack-audit/queue-inputs.json' -o 'recovery-pack-audit/queue-inputs.json'; test "$(git hash-object 'recovery-pack-audit/queue-inputs.json')" = '6007a08d82cdc3906db09f144592877710982b02'
{
 printf 'MA3341 immutable checkpoint %s\n' "$ref"
 python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --df103-only
 python3 run-tools/recover-df9798.py --overlay recovery-pack-audit/queue-inputs.json --overlay-ref "$ref" --df103-only --check-only
 test ! -e ma3306/upstream
 bash -n run-tools/resume-df103-current.sh
 printf 'MA3341 exact fresh scratch restore; no DF99/100 tree or native tests rerun\n'
} >"$root/ma3341/raw/restore.log"
printf '0\n' >"$root/ma3341/run.exit"
