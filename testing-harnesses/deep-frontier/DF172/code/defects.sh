S=$1; cd $S; rm -rf mu; mkdir mu; 
m() { n=$1; mkdir mu/$n; cp -r /home/user/zeros3/*.go /home/user/zeros3/go.mod mu/$n/; ln -s /home/user/zeros3/testdata mu/$n/testdata; python3 - "$S/mu/$n/zeros3.go" "$2" "$3" <<'P'
import sys; p,a,b=sys.argv[1:]; s=open(p).read(); assert s.count(a)==1,(s.count(a),a); open(p,'w').write(s.replace(a,b))
P
(cd mu/$n && go test -c -o t.test . && ./t.test -test.run "TestDF172" 2>&1 | grep -E '^\s*--- FAIL' | head -3 | tr '\n' ' ' > res; echo "$n: $(cat res)"; rm -f t.test); }
m adopt-format-cut-as-content 'pq.endsAt(res.size, p.n, last || p.how == 1 || p.how == 0 && cdcCutAt(data))' 'pq.endsAt(res.size, p.n, true)' &
m offset-index-not-moved 'p.set(1, tcI64, v+x.delta)' 'p.set(1, tcI64, v)' &
wait
m prefix-walk-not-fed '			if walk != nil {
				walk.feed(data)
			}' '' &
m ends-ignore-source 'end = min(end, x.at+e-x.off)' '_ = e' &
wait
m source-not-pinned 'return ComposeSource{Bucket: d.bucket, Key: d.key, ETag: strings.Trim(d.etag, `"`)}' 'return ComposeSource{Bucket: d.bucket, Key: d.key}' &
m part-notes-lost 'res.formatCuts, res.noted = pq.at, opt.part > 0' 'res.formatCuts, res.noted = nil, opt.part > 0' &
wait
