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

// Sponsorship is a `sponsorship` entry: an electorate entry of another
// related group says the ballot deserves a vote (§4).
type Sponsorship struct {
	Ballot string
	Entry  EntryID
	Group  string
	At     Position
	Signed []byte
}

// CheckSponsorship is the appender's check of one sponsorship.
func CheckSponsorship(b *Ballot, s *Sponsorship, v Verifier) error {
	switch {
	case s.Ballot != b.ID:
		return ErrWrongBallot
	case s.At <= b.Proposed || s.At > b.SponsorDeadline:
		return ErrAfterDeadline
	case s.Group == b.ProposerGroup:
		return ErrOwnGroup
	}
	if err := v.Verify(s.Entry, s.Signed); err != nil {
		return fmt.Errorf("%w: %w", ErrBadSignature, err)
	}
	return nil
}

// Open returns the ballot's opening position: the position of the
// sponsorship that completes the governed count, counting one per related
// group. The snapshot is that checkpoint. A ballot short of sponsorship at
// its deadline has lapsed: Open returns ok false.
func Open(b *Ballot, sponsorships []Sponsorship, v Verifier) (open Position, ok bool, err error) {
	if err := b.Validate(); err != nil {
		return 0, false, err
	}
	if b.Sponsors == 0 {
		return b.Proposed, true, nil
	}
	sorted := slices.Clone(sponsorships)
	slices.SortStableFunc(sorted, func(x, y Sponsorship) int { return cmp.Compare(x.At, y.At) })
	dup := duplicated(len(sorted), func(i int) Position { return sorted[i].At })
	groups := make(map[string]bool)
	for i := range sorted {
		s := &sorted[i]
		if dup[i] || CheckSponsorship(b, s, v) != nil || groups[s.Group] {
			continue
		}
		groups[s.Group] = true
		if len(groups) == b.Sponsors {
			return s.At, true, nil
		}
	}
	return 0, false, nil
}

// duplicated marks, in a list sorted by position, every element whose
// position another element shares. A log position holds one entry, so such
// input is malformed; dropping every claimant keeps the result independent
// of input order.
func duplicated(n int, at func(int) Position) []bool {
	dup := make([]bool, n)
	for i := 1; i < n; i++ {
		if at(i) == at(i-1) {
			dup[i], dup[i-1] = true, true
		}
	}
	return dup
}
