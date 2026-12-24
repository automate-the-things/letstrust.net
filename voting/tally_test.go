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
	"errors"
	"fmt"
	"slices"
	"testing"
)

// goodSig accepts every signed object whose bytes are "ok".
var goodSig = VerifierFunc(func(_ EntryID, signed []byte) error {
	if string(signed) != "ok" {
		return errors.New("refused")
	}
	return nil
})

var ok = []byte("ok")

// yesNo is a `trust-root-change` ballot: > 50 % yes, quorum 20 % and 10
// voters (docs/voting.md §8).
func yesNo() *Ballot {
	return &Ballot{
		ID:              "b1",
		Kind:            "trust-root-change",
		Options:         []Option{"yes", "no"},
		Quorum:          Quorum{Share: Ratio{Num: 20, Den: 100}, MinVoters: 10},
		Threshold:       Ratio{Num: 1, Den: 2, Strict: true},
		ProposerGroup:   "g-proposer",
		Sponsors:        10,
		Proposed:        100,
		SponsorDeadline: 200,
		RuleSet:         "1",
	}
}

func equalElectorate(n int) Electorate {
	e := make(Electorate, n)
	for i := range n {
		e[entry(i)] = 1
	}
	return e
}

func entry(i int) EntryID { return EntryID(fmt.Sprintf("op-%03d", i)) }

// cast returns votes by entries first, first+1, ... at positions from at.
func cast(first, n int, o Option, at Position) []Vote {
	vs := make([]Vote, n)
	for i := range n {
		vs[i] = Vote{Ballot: "b1", Entry: entry(first + i), Option: o, At: at + Position(i), Signed: ok}
	}
	return vs
}

var period = Period{Open: 1000, Close: 2000}

func mustTally(t *testing.T, b *Ballot, e Electorate, votes []Vote) *Result {
	t.Helper()
	r, err := Tally(b, period, e, votes, goodSig)
	if err != nil {
		t.Fatalf("Tally: %v", err)
	}
	return r
}

// The worked instance of docs/voting.md §12.1: 180 operators, 40 yes, 18
// no, 3 abstain.
func TestWorkedTrustRootChange(t *testing.T) {
	votes := slices.Concat(cast(0, 40, "yes", 1100), cast(40, 18, "no", 1200), cast(58, 3, Abstain, 1300))
	r := mustTally(t, yesNo(), equalElectorate(180), votes)
	if r.Outcome != (Outcome{Status: Decided, Winner: "yes"}) {
		t.Fatalf("outcome %v, want decided: yes", r.Outcome)
	}
	if r.Participation != 61 || r.Voters != 61 || r.Decisive != 58 || r.Electorate != 180 {
		t.Fatalf("participation %d voters %d decisive %d electorate %d", r.Participation, r.Voters, r.Decisive, r.Electorate)
	}
	if r.Weights["yes"] != 40 || r.Weights["no"] != 18 || r.Weights[Abstain] != 3 {
		t.Fatalf("weights %v", r.Weights)
	}
}

func TestQuorum(t *testing.T) {
	tests := []struct {
		name  string
		votes []Vote
		want  Status
	}{
		// 20 % of 100 is 20 voters' weight; 19 is short.
		{"share short", cast(0, 19, "yes", 1100), Failed},
		{"share met exactly", cast(0, 20, "yes", 1100), Decided},
		// Abstentions count toward the quorum.
		{"abstain counts", slices.Concat(cast(0, 10, "yes", 1100), cast(10, 10, Abstain, 1200)), Decided},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if r := mustTally(t, yesNo(), equalElectorate(100), tc.votes); r.Status != tc.want {
				t.Fatalf("status %v, want %v", r.Status, tc.want)
			}
		})
	}
}

func TestQuorumMinVoters(t *testing.T) {
	// A share met by heavy entries but under 10 distinct voters fails.
	e := equalElectorate(20)
	for i := range 9 {
		e[entry(i)] = 100
	}
	if r := mustTally(t, yesNo(), e, cast(0, 9, "yes", 1100)); r.Status != Failed {
		t.Fatalf("status %v, want failed", r.Status)
	}
}

func TestThreshold(t *testing.T) {
	twoThirds := yesNo()
	twoThirds.Kind = "rule-change"
	twoThirds.Threshold = Ratio{Num: 2, Den: 3}
	tests := []struct {
		name   string
		b      *Ballot
		votes  []Vote
		winner Option
	}{
		{"no wins", yesNo(), slices.Concat(cast(0, 10, "yes", 1100), cast(10, 20, "no", 1200)), "no"},
		{"two thirds reached", twoThirds, slices.Concat(cast(0, 20, "yes", 1100), cast(20, 10, "no", 1200)), "yes"},
		{"two thirds missed", twoThirds, slices.Concat(cast(0, 19, "yes", 1100), cast(19, 10, "no", 1200)), ""},
		{"all abstain", yesNo(), cast(0, 30, Abstain, 1100), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := mustTally(t, tc.b, equalElectorate(100), tc.votes)
			if r.Status != Decided || r.Winner != tc.winner {
				t.Fatalf("outcome %v, want decided %q", r.Outcome, tc.winner)
			}
		})
	}
}

// A tie of the leaders fails the ballot (docs/voting.md §6).
func TestTally_TieEndsFailed(t *testing.T) {
	votes := slices.Concat(cast(0, 15, "yes", 1100), cast(15, 15, "no", 1200))
	if r := mustTally(t, yesNo(), equalElectorate(100), votes); r.Outcome != (Outcome{Status: Failed}) {
		t.Fatalf("outcome %v, want failed with no winner", r.Outcome)
	}
}

func TestThreeOptionTie(t *testing.T) {
	b := yesNo()
	b.Options = []Option{"a", "b", "c"}
	b.Threshold = Ratio{Num: 1, Den: 3, Strict: true}
	votes := slices.Concat(cast(0, 12, "a", 1100), cast(12, 12, "b", 1200), cast(24, 6, "c", 1300))
	if r := mustTally(t, b, equalElectorate(100), votes); r.Outcome != (Outcome{Status: Failed}) {
		t.Fatalf("outcome %v, want failed on a tie of the leaders", r.Outcome)
	}
}

func TestRefusedVotes(t *testing.T) {
	valid := cast(0, 30, "yes", 1100)
	bad := []struct {
		name string
		vote Vote
		err  error
	}{
		{"before the period", Vote{Ballot: "b1", Entry: entry(50), Option: "no", At: 1000, Signed: ok}, ErrOutsidePeriod},
		{"outside the electorate", Vote{Ballot: "b1", Entry: "stranger", Option: "no", At: 1500, Signed: ok}, ErrNotInElectorate},
		{"unknown option", Vote{Ballot: "b1", Entry: entry(52), Option: "maybe", At: 1501, Signed: ok}, ErrUnknownOption},
		{"bad signature", Vote{Ballot: "b1", Entry: entry(53), Option: "no", At: 1502, Signed: []byte("forged")}, ErrBadSignature},
		{"another ballot", Vote{Ballot: "b2", Entry: entry(54), Option: "no", At: 1503, Signed: ok}, ErrWrongBallot},
		{"after the period", Vote{Ballot: "b1", Entry: entry(51), Option: "no", At: 2001, Signed: ok}, ErrOutsidePeriod},
	}
	votes := slices.Clone(valid)
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckVote(yesNo(), period, equalElectorate(100), &tc.vote, goodSig)
			if !errors.Is(err, tc.err) {
				t.Fatalf("CheckVote: %v, want %v", err, tc.err)
			}
		})
		votes = append(votes, tc.vote)
	}
	r := mustTally(t, yesNo(), equalElectorate(100), votes)
	if r.Voters != 30 || r.Weights["no"] != 0 || len(r.Ignored) != len(bad) {
		t.Fatalf("voters %d, no %d, ignored %d", r.Voters, r.Weights["no"], len(r.Ignored))
	}
	for i, ig := range r.Ignored {
		if !errors.Is(ig.Err, bad[i].err) {
			t.Errorf("ignored %d: %v, want %v", i, ig.Err, bad[i].err)
		}
	}
}

func TestReplacedVoteCountsOnce(t *testing.T) {
	// The same 20 entries vote no, then yes. A vote after closing and a
	// forged vote replace nothing.
	votes := slices.Concat(
		cast(0, 20, "no", 1100),
		cast(0, 20, "yes", 1200),
		[]Vote{{Ballot: "b1", Entry: entry(0), Option: "no", At: 2500, Signed: ok}},
		[]Vote{{Ballot: "b1", Entry: entry(1), Option: "no", At: 1300, Signed: []byte("forged")}},
	)
	r := mustTally(t, yesNo(), equalElectorate(100), votes)
	if r.Voters != 20 || r.Weights["yes"] != 20 || r.Weights["no"] != 0 || r.Replaced != 20 {
		t.Fatalf("voters %d yes %d no %d replaced %d", r.Voters, r.Weights["yes"], r.Weights["no"], r.Replaced)
	}
	if r.Winner != "yes" {
		t.Fatalf("winner %q", r.Winner)
	}
}

func TestDuplicatePositionIgnoresEveryClaimant(t *testing.T) {
	votes := slices.Concat(cast(0, 20, "yes", 1100), []Vote{
		{Ballot: "b1", Entry: entry(30), Option: "no", At: 1500, Signed: ok},
		{Ballot: "b1", Entry: entry(31), Option: "no", At: 1500, Signed: ok},
	})
	r := mustTally(t, yesNo(), equalElectorate(100), votes)
	if r.Weights["no"] != 0 || len(r.Ignored) != 2 || !errors.Is(r.Ignored[0].Err, ErrDuplicatePosition) {
		t.Fatalf("no %d ignored %v", r.Weights["no"], r.Ignored)
	}
}

func sponsors(n int, at Position) []Sponsorship {
	ss := make([]Sponsorship, n)
	for i := range n {
		ss[i] = Sponsorship{Ballot: "b1", Entry: entry(i), Group: fmt.Sprintf("g-%d", i), At: at + Position(i), Signed: ok}
	}
	return ss
}

func TestOpen(t *testing.T) {
	b := yesNo()
	open, isOpen, err := Open(b, sponsors(12, 150), goodSig)
	if err != nil || !isOpen || open != 159 {
		t.Fatalf("Open = %d %v %v, want 159 (the tenth sponsorship)", open, isOpen, err)
	}

	// Own group, one group twice and late sponsorships do not count.
	ss := sponsors(9, 150)
	ss = append(ss,
		Sponsorship{Ballot: "b1", Entry: "p", Group: "g-proposer", At: 170, Signed: ok},
		Sponsorship{Ballot: "b1", Entry: "x", Group: "g-0", At: 171, Signed: ok},
		Sponsorship{Ballot: "b1", Entry: "late", Group: "g-late", At: 201, Signed: ok},
	)
	if _, isOpen, err := Open(b, ss, goodSig); err != nil || isOpen {
		t.Fatalf("Open = %v %v, want lapsed", isOpen, err)
	}
	if err := CheckSponsorship(b, &ss[9], goodSig); !errors.Is(err, ErrOwnGroup) {
		t.Fatalf("own group: %v", err)
	}
	if err := CheckSponsorship(b, &ss[11], goodSig); !errors.Is(err, ErrAfterDeadline) {
		t.Fatalf("late: %v", err)
	}
}

// The row's acceptance: the recount equals the published outcome for a
// lapsed, a failed-quorum, a decided and a tied ballot, and a differing
// outcome is reported with the counted votes' positions.
func TestRecount(t *testing.T) {
	closeAt := func(open Position) Position { return open + 1000 }
	e := equalElectorate(100)
	tests := []struct {
		name  string
		ss    []Sponsorship
		votes []Vote
		want  Outcome
	}{
		{"lapsed", sponsors(9, 150), nil, Outcome{Status: Lapsed}},
		{"failed quorum", sponsors(10, 150), cast(0, 19, "yes", 300), Outcome{Status: Failed}},
		{"decided", sponsors(10, 150), cast(0, 25, "yes", 300), Outcome{Status: Decided, Winner: "yes"}},
		{"tied", sponsors(10, 150), slices.Concat(cast(0, 15, "yes", 300), cast(15, 15, "no", 400)), Outcome{Status: Failed}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Recount(yesNo(), tc.ss, closeAt, e, tc.votes, goodSig)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.Check(tc.want); err != nil {
				t.Fatalf("recount: %v", err)
			}
		})
	}

	r, err := Recount(yesNo(), sponsors(10, 150), closeAt, e, cast(0, 25, "yes", 300), goodSig)
	if err != nil {
		t.Fatal(err)
	}
	err = r.Check(Outcome{Status: Decided, Winner: "no"})
	var m *MismatchError
	if !errors.As(err, &m) || len(m.Positions) != 25 || m.Positions[0] != 300 || m.Recount.Winner != "yes" {
		t.Fatalf("mismatch: %v", err)
	}
}

func TestInvalidInputs(t *testing.T) {
	mutate := []func(*Ballot){
		func(b *Ballot) { b.ID = "" },
		func(b *Ballot) { b.Options = []Option{"yes"} },
		func(b *Ballot) { b.Options = []Option{"yes", "yes"} },
		func(b *Ballot) { b.Options = []Option{"yes", Abstain} },
		func(b *Ballot) { b.Quorum.Share.Den = 0 },
		func(b *Ballot) { b.Quorum.Share = Ratio{Num: 2, Den: 1} },
		func(b *Ballot) { b.Threshold = Ratio{Num: 0, Den: 1} },
		func(b *Ballot) { b.SponsorDeadline = b.Proposed - 1 },
	}
	for i, m := range mutate {
		b := yesNo()
		m(b)
		if _, err := Tally(b, period, equalElectorate(10), nil, goodSig); !errors.Is(err, ErrInvalidBallot) {
			t.Errorf("case %d: %v, want ErrInvalidBallot", i, err)
		}
	}
	if _, err := Tally(yesNo(), Period{Open: 5, Close: 5}, equalElectorate(10), nil, goodSig); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("period: %v", err)
	}
	huge := Electorate{"a": ^uint64(0), "b": 1}
	if _, err := Tally(yesNo(), period, huge, nil, goodSig); !errors.Is(err, ErrWeightOverflow) {
		t.Errorf("overflow: %v", err)
	}
}

func TestLargeWeightsDoNotOverflowRatios(t *testing.T) {
	big := ^uint64(0) / 4
	e := Electorate{"a": big, "b": big, "c": big}
	votes := []Vote{
		{Ballot: "b1", Entry: "a", Option: "yes", At: 1100, Signed: ok},
		{Ballot: "b1", Entry: "b", Option: "yes", At: 1101, Signed: ok},
		{Ballot: "b1", Entry: "c", Option: "no", At: 1102, Signed: ok},
	}
	b := yesNo()
	b.Quorum.MinVoters = 3
	if r := mustTally(t, b, e, votes); r.Winner != "yes" {
		t.Fatalf("outcome %v", r.Outcome)
	}
}
