cd $(dirname $0); Z=./z3d; rm -rf ss m1 m2 m3; mkdir m1 m2 m3
ID=$($Z tree create -store ss | python3 -c 'import json,sys;print(json.load(sys.stdin)["tree"])')
export AWS_ACCESS_KEY_ID=k AWS_SECRET_ACCESS_KEY=s
$Z serve -store ss -addr 127.0.0.1:9191 -access-key kkkk -secret-key ssssssss -maintenance all -maintenance-interval 1s -mount-rw m1=tree:$ID & P=$!; sleep 1
cp -r devsrc/src/net m1/ ; exec 7<m1/net/http/server.go; rm -r m1/net/http; sleep 2; echo x > m1/y; sync
kill $P; sleep 1; ls m1 | head -3; cat <&7 | wc -c; exec 7<&-; wait $P; echo exit $?
$Z tree check -store ss $ID | grep files; $Z mount -store ss tree:$ID m2 & P=$!; sleep 0.7; diff -r devsrc/src/net m2/net | head -3; cat m2/y; cd m2; kill $P; sleep 0.3; kill $P; wait $P; echo exit $?; ls; cd ..
