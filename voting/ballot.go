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
	"math/bits"
)

// Position is a log position: an entry's index in the network's
// transparency log. Positions order every object the tally reads.
type Position uint64

// EntryID names one electorate entry. Identity-based electorates hold one
// entry per related group, so an EntryID stands for that group.
type EntryID string

// Option is one named option of a ballot.
type Option string

// Abstain counts toward participation and the quorum, never toward the
// threshold (§2: abstain is not decisive).
const Abstain Option = "abstain"

// Ratio is a share Num/Den. Strict means the share must be exceeded
// ("> 50 %"); otherwise it must be reached ("≥ 2/3", "20 %").
type Ratio struct {
	Num, Den uint64
	Strict   bool
}

// String prints the ratio as the kinds' table writes it.
func (r Ratio) String() string {
	op := "≥"
	if r.Strict {
		op = ">"
	}
	return fmt.Sprintf("%s %d/%d", op, r.Num, r.Den)
}

func (r Ratio) valid() bool { return r.Den > 0 && r.Num <= r.Den }

// met reports whether part/whole meets the ratio, without overflow: it
// compares part*Den with whole*Num as 128-bit products.
func (r Ratio) met(part, whole uint64) bool {
	c := mulCmp(part, r.Den, whole, r.Num)
	if r.Strict {
		return c > 0
	}
	return c >= 0
}

// mulCmp compares a*b with c*d exactly.
func mulCmp(a, b, c, d uint64) int {
	h1, l1 := bits.Mul64(a, b)
	h2, l2 := bits.Mul64(c, d)
	if h1 != h2 {
		return cmp.Compare(h1, h2)
	}
	return cmp.Compare(l1, l2)
}

// Quorum is the minimum participation: a share of the electorate's total
// weight and a minimum count of distinct voters. Both must be met. A kind
// with no quorum uses Ratio{Num: 0, Den: 1} and MinVoters 0.
type Quorum struct {
	Share     Ratio
	MinVoters int
}

// Ballot is the part of a `ballot` object the tally reads (§2). The subject,
// effect, electorate and weight rules are evaluated elsewhere: the
// electorate and its weights arrive fixed at the snapshot as an Electorate.
type Ballot struct {
	// ID is the ballot's identity: the digest of its log entry.
	ID string
	// Kind is the registered ballot kind (§8).
	Kind string
	// Options are the ballot's named options, two or more, unique, never
	// Abstain.
	Options []Option
	// Quorum and Threshold are the kind's values at RuleSet.
	Quorum    Quorum
	Threshold Ratio
	// ProposerGroup is the proposer's related group; sponsorships from it
	// do not count (§4).
	ProposerGroup string
	// Sponsors is the governed number of sponsorships the ballot needs to
	// open; zero opens it at its own position.
	Sponsors int
	// Proposed is the position of the ballot entry; SponsorDeadline is the
	// last position at which a sponsorship counts.
	Proposed        Position
	SponsorDeadline Position
	// RuleSet is the version of the kind's rule on the governed list at
	// proposal.
	RuleSet string
}

// Validate checks the ballot definition.
func (b *Ballot) Validate() error {
	if b.ID == "" {
		return fmt.Errorf("%w: no ID", ErrInvalidBallot)
	}
	if len(b.Options) < 2 {
		return fmt.Errorf("%w: %d options, need two or more", ErrInvalidBallot, len(b.Options))
	}
	seen := make(map[Option]bool, len(b.Options))
	for _, o := range b.Options {
		switch {
		case o == "":
			return fmt.Errorf("%w: empty option", ErrInvalidBallot)
		case o == Abstain:
			return fmt.Errorf("%w: %q is not an option", ErrInvalidBallot, Abstain)
		case seen[o]:
			return fmt.Errorf("%w: option %q twice", ErrInvalidBallot, o)
		}
		seen[o] = true
	}
	if !b.Quorum.Share.valid() {
		return fmt.Errorf("%w: quorum share %d/%d", ErrInvalidBallot, b.Quorum.Share.Num, b.Quorum.Share.Den)
	}
	if b.Quorum.MinVoters < 0 {
		return fmt.Errorf("%w: negative minimum voters", ErrInvalidBallot)
	}
	if !b.Threshold.valid() || b.Threshold.Num == 0 {
		return fmt.Errorf("%w: threshold %d/%d", ErrInvalidBallot, b.Threshold.Num, b.Threshold.Den)
	}
	if b.Sponsors < 0 {
		return fmt.Errorf("%w: negative sponsorship count", ErrInvalidBallot)
	}
	if b.SponsorDeadline < b.Proposed {
		return fmt.Errorf("%w: sponsorship window ends before the proposal", ErrInvalidBallot)
	}
	return nil
}

func (b *Ballot) hasOption(o Option) bool {
	for _, x := range b.Options {
		if x == o {
			return true
		}
	}
	return false
}

// Electorate is the electorate fixed at the snapshot: each entry's weight.
// An entry of weight zero is in the electorate but weighs nothing.
type Electorate map[EntryID]uint64

// Total is the electorate's total weight.
func (e Electorate) Total() (uint64, error) {
	var total uint64
	for _, w := range e {
		var carry uint64
		total, carry = bits.Add64(total, w, 0)
		if carry != 0 {
			return 0, ErrWeightOverflow
		}
	}
	return total, nil
}

// Verifier checks a signed object through the platform SDK: that Signed is a
// valid envelope of this network, signed for the named entry. Signed carries
// the envelope bytes as received; the decoder that filled the other fields
// read them from the same verified payload.
type Verifier interface {
	Verify(signer EntryID, signed []byte) error
}

// VerifierFunc adapts a function to a Verifier.
type VerifierFunc func(signer EntryID, signed []byte) error

// Verify calls f.
func (f VerifierFunc) Verify(signer EntryID, signed []byte) error { return f(signer, signed) }
