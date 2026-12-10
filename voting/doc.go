// Package voting is the core of the network's generic voting component
// (docs/voting.md): a ballot's definition, the opening rule, vote checks and
// the pure tally that anyone runs to recount a ballot from the log.
//
// The package is pure: it reads no clock, no network and no log, and it
// implements no signature algorithm. Signatures are checked through the
// Verifier the caller passes, which the platform SDK provides. The signed
// envelopes, the log reader and the effect hooks are other rows; they decode
// log entries into the types here and act on the Result.
//
// Every function is deterministic: the same ballot, electorate, votes and
// verifier give the same Result whatever order the votes arrive in, so a
// recount on any node equals the published outcome or proves it wrong.
package voting
