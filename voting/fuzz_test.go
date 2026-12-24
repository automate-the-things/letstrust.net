// Copyright (c) 2026 Jeremy Hahn
// Copyright (c) 2026 Automate The Things, LLC
//
// This file is part of letstrust.net.
//
// letstrust.net is dual-licensed:
//
// 1. GNU Affero General Public License v3.0 (AGPL-3.0)
//    See LICENSE file or visit https://www.gnu.org/licenses/agpl-3.0.html
//
// 2. Commercial License
//    Contact licensing@automatethethings.com for commercial licensing options.

package voting

import (
	"slices"
	"testing"
)

// FuzzTallyOrderIndependent decodes arbitrary bytes into votes and checks
// the tally's promises: it never fails on any votes, its outcome and counted
// votes do not depend on the order the votes arrive in, and no entry is
// counted twice.
func FuzzTallyOrderIndependent(f *testing.F) {
	f.Add([]byte{0, 1, 10, 1, 1, 20, 2, 0, 30, 0, 1, 40})
	f.Add([]byte{5, 3, 200, 5, 1, 201, 5, 2, 201})
	f.Fuzz(func(t *testing.T, data []byte) {
		options := []Option{"yes", "no", Abstain, "maybe"}
		var votes []Vote
		for i := 0; i+2 < len(data); i += 3 {
			votes = append(votes, Vote{
				Ballot: "b1",
				Entry:  entry(int(data[i] % 16)), // some entries outside the electorate
				Option: options[int(data[i+1])%len(options)],
				At:     Position(900 + int(data[i+2])*10),
				Signed: ok,
			})
		}
		b := yesNo()
		b.Quorum.MinVoters = 1
		e := equalElectorate(12)

		r1, err := Tally(b, period, e, votes, goodSig)
		if err != nil {
			t.Fatal(err)
		}
		rev := slices.Clone(votes)
		slices.Reverse(rev)
		r2, err := Tally(b, period, e, rev, goodSig)
		if err != nil {
			t.Fatal(err)
		}
		if r1.Outcome != r2.Outcome || !slices.EqualFunc(r1.Counted, r2.Counted, func(x, y Vote) bool {
			return x.Entry == y.Entry && x.Option == y.Option && x.At == y.At
		}) {
			t.Fatalf("order changed the tally: %v %v", r1.Outcome, r2.Outcome)
		}
		seen := map[EntryID]bool{}
		for _, v := range r1.Counted {
			if seen[v.Entry] {
				t.Fatalf("entry %s counted twice", v.Entry)
			}
			seen[v.Entry] = true
		}
		if r1.Voters != len(r1.Counted) || r1.Participation > r1.Electorate {
			t.Fatalf("voters %d counted %d participation %d electorate %d", r1.Voters, len(r1.Counted), r1.Participation, r1.Electorate)
		}
	})
}
