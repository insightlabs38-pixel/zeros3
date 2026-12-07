#!/bin/bash
# background lease renewer: checkpoint if the last F24 commit is older than 11 minutes
while true; do
  sleep 60
  [ -f /home/user/f24/STOP_RENEW ] && exit 0
  last=$(cd /home/user/pub && git log -1 --format=%ct)
  now=$(date +%s)
  if [ $((now-last)) -ge 660 ]; then
    /home/user/f24/checkpoint.sh "Lease renewal; work continues in progress." >>/home/user/f24/renewer.log 2>&1 || echo "renew failed $(date -u)" >>/home/user/f24/renewer.log
  fi
done
