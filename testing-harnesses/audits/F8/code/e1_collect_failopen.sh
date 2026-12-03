#!/usr/bin/env bash
# E1: `remote collect` with a live stub it cannot read (EACCES: root-owned 0600,
# as left by an accidental `sudo` run) or whose sidecar is missing.
# Expected (fail closed): nothing deleted / refusal. Observed: see raw/e1_*.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); source "$HERE/f8lib.sh"
VARIANT=$1   # eacces | nosidecar | magic
GRACE=${GRACE:-1s}   # "default" passes no -grace (engine default 15m)
WAIT=${WAIT:-2}     # seconds between offload and collect
GF=""; [ "$GRACE" = default ] || GF="-grace $GRACE"
"$HERE/setup_offloaded.sh" 6 1200000 >/dev/null 2>&1
COLD="$W/store/tiers/cold/packs"
STUB=$(ls "$COLD"/*.remote | head -1); STUB=${STUB%.remote}.pack; ID=$(basename "$STUB" .pack)
echo "victim pack $ID"
echo "remote objects before: $(remote_keys | wc -l)"
AS=""
if [ "$VARIANT" = eacces ]; then
  chown -R 65534:65534 "$W/store"; chown 0:0 "$STUB"; chmod 600 "$STUB"
  AS="setpriv --reuid=65534 --regid=65534 --clear-groups"
elif [ "$VARIANT" = magic ]; then
  # one damaged byte in the stub header (media corruption of 1 byte)
  printf 'X' | dd of="$STUB" bs=1 seek=0 count=1 conv=notrunc status=none
else
  rm "$COLD/$ID.remote"
fi
sleep "$WAIT"
echo "--- remote status ($VARIANT)"; $AS env ZEROS3_REMOTE_ACCESS_KEY_ID=$RAK ZEROS3_REMOTE_SECRET_ACCESS_KEY=$RSK "$ZBIN" remote status -store "$W/store" -json 2>&1 | grep -E '"remote_packs"|"local_cold|retired'
echo "--- collect dry run"; $AS env ZEROS3_REMOTE_ACCESS_KEY_ID=$RAK ZEROS3_REMOTE_SECRET_ACCESS_KEY=$RSK "$ZBIN" remote collect -store "$W/store" $GF -json 2>&1 | tr -d ' \n'; echo
echo "--- collect apply"; $AS env ZEROS3_REMOTE_ACCESS_KEY_ID=$RAK ZEROS3_REMOTE_SECRET_ACCESS_KEY=$RSK "$ZBIN" remote collect -store "$W/store" $GF -apply -json 2>&1 | tr -d ' \n'; echo
echo "remote objects after: $(remote_keys | wc -l); victim object present: $(remote_keys | grep -c "$ID")"
# Undo the local cause: permission fixed (eacces) or sidecar restored from the
# pre-collect copy is impossible (nosidecar: it is gone); then read everything.
[ "$VARIANT" = eacces ] && chown -R 0:0 "$W/store" && chmod 644 "$STUB"
echo "sidecars now: $(ls "$COLD" | grep -c '\.remote$') live, $(ls "$COLD" | grep -c 'remote-retired') retired"
start_local; check_oracle "$W/bodies/oracle.txt"; stop_local
echo "--- verify -deep"; "$ZBIN" verify -store "$W/store" -deep 2>&1 | tail -4
