#!/bin/bash
# focused regression suites (no final DF gates): folded candidate vs pin, then G1 retire-all lane and -race on TestF47
SEL='TestDF(24|27|28|37|41|45|48|54|72|79|85|92|101|105|116|118|120|125|126)|Maint|Repair|Scrub|TestPack_Parity|TestFB07|TestF47'
O=/home/user/f47raw/tests
cd /home/user/wt/fold && go test -count=1 -timeout 60m -run "$SEL" . > $O/fold-focused.txt 2>&1; echo "exit $?" >> $O/fold-focused.txt
cd /home/user/wt/pin && go test -count=1 -timeout 60m -run "$SEL" . > $O/pin-focused.txt 2>&1; echo "exit $?" >> $O/pin-focused.txt
cd /home/user/wt/fold && ZEROS3_G1_RETIRE_ALL=1 go test -count=1 -timeout 20m -run 'TestF47|TestDF120' . > $O/fold-g1retire-f47.txt 2>&1; echo "exit $?" >> $O/fold-g1retire-f47.txt
cd /home/user/wt/fold && go test -race -count=1 -timeout 30m -run 'TestF47' . > $O/fold-race-f47.txt 2>&1; echo "exit $?" >> $O/fold-race-f47.txt
echo regdone > $O/done
