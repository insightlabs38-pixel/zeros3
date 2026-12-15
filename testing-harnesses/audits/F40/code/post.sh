#!/bin/bash
# post.sh job...: post-freeze queue; waits for the held-out queues, runs the jobs, then the interleaved A/B (ab.sh 3).
sleep 20
while pgrep -f 'code/(after|queue)\.sh' >/dev/null; do sleep 10; done
LAB=/home/user/f40/lab/native.test /home/user/f40/code/queue.sh "$@"
/home/user/f40/code/ab.sh 3
