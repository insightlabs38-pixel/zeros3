#!/usr/bin/env bash
# DF38 C1: F8 E2 with a managed backup instead of `cp -a`. Uses F8's harness
# (F8=<audits/F8/code>, ZBIN, W). The original deletes k000/k001, prunes, gc,
# collects (grace 1s); the artifact is restored (reader and local modes) and
# every acknowledged object is read back against the independent oracle.
set -u
F8=${F8:?F8 code dir}; source "$F8/f8lib.sh"
GRACE=${GRACE:-1s}
NO_OFFLOAD=1 "$F8/setup_offloaded.sh" 6 1200000 >/dev/null 2>&1
"$ZBIN" remote manage -store "$W/store" -init -apply -json | tr -d ' \n'; echo
"$ZBIN" remote offload -store "$W/store" -apply -json -bundle-below 1048576 >"$W/offload.json" 2>&1; echo "offload exit $?"
cp "$W/bodies/oracle.txt" "$W/backup-oracle.txt"
"$ZBIN" remote backup create -store "$W/store" -dest "$W/backup" -json >"$W/create.json"; echo "create exit $?"
grep -E '"(backup_id|objects|verified_bytes|registry_generation)"' "$W/create.json" | tr -d ' \n'; echo
echo "backup taken: $(find "$W/backup/store" -name '*.remote' | wc -l) live sidecars, remote payload objects $(remote_keys | grep -c -E '/(packs|bundles)/')"
start_local; del_obj k000; del_obj k001; stop_local
"$ZBIN" versions prune -store "$W/store" -bucket b -keep-last 0 -apply >/dev/null 2>&1; echo "prune exit $?"
"$ZBIN" gc -store "$W/store" -apply -json 2>&1 | grep -E '"packs_deleted"' | tr -d ' \n'; echo
sleep 2
"$ZBIN" remote collect -store "$W/store" -grace $GRACE -apply -json 2>&1 | tr -d ' \n' | cut -c1-600; echo
echo "remote payload objects after collect: $(remote_keys | grep -c -E '/(packs|bundles)/')"
"$ZBIN" remote backup verify -artifact "$W/backup" -json | tr -d ' \n'; echo
for mode in reader local; do
  rm -rf "$W/r-$mode"
  "$ZBIN" remote backup restore -artifact "$W/backup" -dest "$W/r-$mode" -mode $mode -json | tr -d ' \n'; echo
  rm -rf "$W/store.live"; mv "$W/store" "$W/store.live"; cp -a "$W/r-$mode" "$W/store"   # serve the restore at the harness path
  [ $mode = local ] && stop_backend
  echo "--- restored ($mode), remote cache dir: $(ls "$W/store" | grep -c remote-cache)"
  start_local; check_oracle "$W/backup-oracle.txt"
  code=$(curl -s -o /dev/null -w '%{http_code}' -X PUT --aws-sigv4 "aws:amz:$REG:s3" --user "$AK:$SK" -T /etc/hostname "http://127.0.0.1:$LPORT/b/newkey"); echo "write to restored ($mode): HTTP $code"
  stop_local
  "$ZBIN" verify -store "$W/store" -deep 2>&1 | tail -1
  rm -rf "$W/store"; mv "$W/store.live" "$W/store"
  [ $mode = local ] && start_backend
done
