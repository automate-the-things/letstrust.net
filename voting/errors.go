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
	"strings"
)

// The typed errors. A vote or sponsorship that fails a check is refused at
// append with one of them and, if present in the log anyway, ignored by every
// tally with the same error.
var (
	// ErrInvalidBallot: the ballot definition breaks a rule of §2.
	ErrInvalidBallot = errors.New("voting: invalid ballot")
	// ErrWrongBallot: the vote or sponsorship names another ballot.
	ErrWrongBallot = errors.New("voting: names another ballot")
	// ErrOutsidePeriod: the vote is not after the opening and at or before
	// the closing checkpoint.
	ErrOutsidePeriod = errors.New("voting: outside the voting period")
	// ErrNotInElectorate: the voter is not an entry of the electorate fixed
	// at the snapshot.
	ErrNotInElectorate = errors.New("voting: not in the electorate")
	// ErrUnknownOption: the option is not one of the ballot's, nor abstain.
	ErrUnknownOption = errors.New("voting: unknown option")
	// ErrBadSignature: the Verifier refused the signed object.
	ErrBadSignature = errors.New("voting: bad signature")
	// ErrDuplicatePosition: two objects claim the same log position.
	ErrDuplicatePosition = errors.New("voting: duplicate log position")
	// ErrOwnGroup: a sponsorship from the proposer's own related group.
	ErrOwnGroup = errors.New("voting: sponsorship from the proposer's group")
	// ErrAfterDeadline: a sponsorship after the sponsorship window.
	ErrAfterDeadline = errors.New("voting: after the sponsorship window")
	// ErrWeightOverflow: the electorate's total weight exceeds 2^64-1.
	ErrWeightOverflow = errors.New("voting: electorate weight overflows")
	// ErrInvalidPeriod: the closing position is not after the opening one.
	ErrInvalidPeriod = errors.New("voting: invalid period")
)

// MismatchError reports a published outcome that differs from the recount.
// Positions are the log positions of the votes the recount counted, in
// order: with the ballot and the electorate they are the proof (§6).
type MismatchError struct {
	Published Outcome
	Recount   Outcome
	Positions []Position
}

func (e *MismatchError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "voting: published outcome %s differs from the recount %s (counted votes at", e.Published, e.Recount)
	for _, p := range e.Positions {
		fmt.Fprintf(&b, " %d", p)
	}
	b.WriteString(")")
	return b.String()
}

// Is lets errors.Is match any *MismatchError.
func (e *MismatchError) Is(target error) bool {
	_, ok := target.(*MismatchError)
	return ok
}
