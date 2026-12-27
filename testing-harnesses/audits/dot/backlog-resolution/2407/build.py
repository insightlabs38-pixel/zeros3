from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (c remoteSidecar) validate() error {');j=s.index('\n}\n',i)+2
f=s[i:j]
a='''	case !remoteObjectKeyOK(c.Key):
		return fmt.Errorf("invalid object key %q", c.Key)'''
b=a+'''
    case !isLowerHex(c.ObjectSHA256, 64):
        return errors.New("object digest is malformed")
    case strings.HasPrefix(c.Key, "bundles/") && c.Key != "bundles/"+c.ObjectSHA256+remoteBundleSuffix:
        return errors.New("bundle key contradicts its object digest")'''
assert f.count(a)==1
Path(sys.argv[2]).write_text(s[:i]+f.replace(a,b,1)+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("fmt";"errors";"strings")\n'+f.replace('validate()', 'stockValidate2407()',1)+'\n')
