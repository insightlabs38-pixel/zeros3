#!/bin/bash
# after.sh LABBIN job...: waits for any running queue, then runs queue.sh with LAB=LABBIN.
while pgrep -f 'code/queue.sh' >/dev/null; do sleep 10; done
LAB=$1 exec /home/user/f40/code/queue.sh "${@:2}"
