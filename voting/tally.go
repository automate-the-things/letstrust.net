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
	"cmp"
	"fmt"
	"slices"
)

// Period is the voting period: votes after Open and at or before Close
// count. Open is the opening checkpoint's position (Open returns it); Close
// is the closing checkpoint's, which the checkpoint layer derives from the
// kind's period.
type Period struct {
	Open, Close Position
}

// Vote is a `vote` entry (§5): one option or Abstain, by one electorate
// entry, at one log position.
type Vote struct {
	Ballot string
	Entry  EntryID
	Option Option
	At     Position
	Signed []byte
}

// CheckVote is the appender's check of one vote, in the order cheapest
// first. The tally applies the same check and ignores what it refuses.
func CheckVote(b *Ballot, p Period, e Electorate, vote *Vote, v Verifier) error {
	switch {
	case vote.Ballot != b.ID:
		return ErrWrongBallot
	case vote.At <= p.Open || vote.At > p.Close:
		return ErrOutsidePeriod
	}
	if _, ok := e[vote.Entry]; !ok {
		return ErrNotInElectorate
	}
	if vote.Option != Abstain && !b.hasOption(vote.Option) {
		return ErrUnknownOption
	}
	if err := v.Verify(vote.Entry, vote.Signed); err != nil {
		return fmt.Errorf("%w: %w", ErrBadSignature, err)
	}
	return nil
}

// Status is a closed or lapsed ballot's result (§4).
type Status int

const (
	// Lapsed: short of sponsorship at the deadline; never opened.
	Lapsed Status = iota + 1
	// Failed: closed without the quorum, or with the leading options tied.
	// The subject keeps its current state.
	Failed
	// Decided: closed with the quorum and no tie. Winner is the option that
	// met the threshold, or empty when none did: the subject keeps its
	// current state.
	Decided
)

func (s Status) String() string {
	switch s {
	case Lapsed:
		return "lapsed"
	case Failed:
		return "failed"
	case Decided:
		return "decided"
	}
	return fmt.Sprintf("status(%d)", int(s))
}

// Outcome is what an `outcome` entry asserts and what a recount compares.
type Outcome struct {
	Status Status
	Winner Option
}

func (o Outcome) String() string {
	if o.Status == Decided {
		if o.Winner == "" {
			return "decided: no change"
		}
		return "decided: " + string(o.Winner)
	}
	return o.Status.String()
}

// Ignored is a vote the tally did not count, with the reason.
type Ignored struct {
	Vote Vote
	Err  error
}

// Result is a tally's full account: the outcome and every input to it.
type Result struct {
	Outcome
	// Weights is the counted weight per option, Abstain included.
	Weights map[Option]uint64
	// Participation is the counted weight of every voter; Voters their
	// number; Electorate the electorate's total weight.
	Participation uint64
	Voters        int
	Electorate    uint64
	// Decisive is the weight cast on options other than Abstain.
	Decisive uint64
	// Counted are the votes that counted, one per entry, by position.
	Counted []Vote
	// Replaced counts valid votes a later vote of the same entry replaced.
	Replaced int
	// Ignored are the refused votes, by position.
	Ignored []Ignored
}

// Tally counts a closed ballot (§6). It is a pure function of the ballot,
// the period, the electorate fixed at the snapshot, the votes and the
// verifier; the order of votes does not matter. An entry's last valid vote
// at or before Close counts. An error means the inputs, not a vote, are
// malformed.
func Tally(b *Ballot, p Period, e Electorate, votes []Vote, v Verifier) (*Result, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}
	if p.Close <= p.Open {
		return nil, ErrInvalidPeriod
	}
	total, err := e.Total()
	if err != nil {
		return nil, err
	}

	sorted := slices.Clone(votes)
	slices.SortStableFunc(sorted, func(x, y Vote) int { return cmp.Compare(x.At, y.At) })
	dup := duplicated(len(sorted), func(i int) Position { return sorted[i].At })

	r := &Result{Weights: make(map[Option]uint64), Electorate: total}
	last := make(map[EntryID]int) // entry -> index into sorted of its counted vote
	for i := range sorted {
		vote := &sorted[i]
		var err error
		if dup[i] {
			err = ErrDuplicatePosition
		} else {
			err = CheckVote(b, p, e, vote, v)
		}
		if err != nil {
			r.Ignored = append(r.Ignored, Ignored{Vote: *vote, Err: err})
			continue
		}
		if _, ok := last[vote.Entry]; ok {
			r.Replaced++
		}
		last[vote.Entry] = i
	}

	for i := range sorted {
		vote := sorted[i]
		if j, ok := last[vote.Entry]; !ok || j != i {
			continue
		}
		w := e[vote.Entry] // no overflow: every partial sum is at most total
		r.Counted = append(r.Counted, vote)
		r.Weights[vote.Option] += w
		r.Participation += w
		r.Voters++
		if vote.Option != Abstain {
			r.Decisive += w
		}
	}

	if r.Voters < b.Quorum.MinVoters || !b.Quorum.Share.met(r.Participation, total) {
		r.Status = Failed
		return r, nil
	}
	win, tied := winner(b, r)
	if tied {
		r.Status = Failed
		return r, nil
	}
	r.Status = Decided
	r.Winner = win
	return r, nil
}

// winner is the option with the most decisive weight if it meets the
// threshold, otherwise none. tied reports that another option has the same
// weight as the leader: the ballot then fails (§6: ties fail closed). With no
// decisive weight there is neither a leader nor a tie.
func winner(b *Ballot, r *Result) (win Option, tied bool) {
	if r.Decisive == 0 {
		return "", false
	}
	var best Option
	var bestW uint64
	tie := false
	for _, o := range b.Options {
		w := r.Weights[o]
		switch {
		case best == "" || w > bestW:
			best, bestW, tie = o, w, false
		case w == bestW:
			tie = true
		}
	}
	if tie {
		return "", true
	}
	if !b.Threshold.met(bestW, r.Decisive) {
		return "", false
	}
	return best, false
}

// Recount runs the whole ballot from its log entries: it finds the opening
// position from the sponsorships (Lapsed if the count is not reached), asks
// closeAt for the closing position, and tallies.
func Recount(b *Ballot, sponsorships []Sponsorship, closeAt func(open Position) Position, e Electorate, votes []Vote, v Verifier) (*Result, error) {
	open, ok, err := Open(b, sponsorships, v)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &Result{Outcome: Outcome{Status: Lapsed}}, nil
	}
	return Tally(b, Period{Open: open, Close: closeAt(open)}, e, votes, v)
}

// Check compares a published outcome with the recount. A difference is a
// *MismatchError that carries the counted votes' positions as proof.
func (r *Result) Check(published Outcome) error {
	if published == r.Outcome {
		return nil
	}
	pos := make([]Position, len(r.Counted))
	for i, vote := range r.Counted {
		pos[i] = vote.At
	}
	return &MismatchError{Published: published, Recount: r.Outcome, Positions: pos}
}
