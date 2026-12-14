// Package eventid computes floatilla's deterministic event IDs, so the same
// change seen twice (webhook and reconcile, or a redelivery) gets the same ID.
//
// This package is hand-written; it lives in the gen/go module so every Go
// consumer (core, the agents desk's sidecar) shares one implementation.
//
// Algorithm (v1), which the TypeScript runner must match exactly:
//
//	input = "floatilla.event-id.v1" || 0x00
//	for each field in (source, entity, revision, change):
//	    input ||= uint32_be(len(utf8(field))) || utf8(field)
//	id = lowercase_hex(sha256(input)[0:16])   // 32 hex characters
//
// source and change must be non-empty; every field must be valid UTF-8.
// Fields are hashed exactly as given, so callers normalise them first (see
// docs/contract.md for the conventions per event kind). The shared test
// vectors are in testdata/vectors.json.
package eventid

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"unicode/utf8"
)

const domain = "floatilla.event-id.v1\x00"

// New returns the event ID for a change to an entity.
//
//   - source: the source that saw it, for example "github".
//   - entity: the stable entity reference, for example "github:owner/repo#42".
//   - revision: what makes this change distinct, for example the head SHA,
//     the review ID or the Plane updated_at. May be empty.
//   - change: what happened, for example "pull_request.opened".
func New(source, entity, revision, change string) (string, error) {
	if source == "" {
		return "", errors.New("eventid: source is required")
	}
	if change == "" {
		return "", errors.New("eventid: change is required")
	}
	h := sha256.New()
	h.Write([]byte(domain))
	var n [4]byte
	for _, f := range [...]string{source, entity, revision, change} {
		if !utf8.ValidString(f) {
			return "", errors.New("eventid: fields must be valid UTF-8")
		}
		binary.BigEndian.PutUint32(n[:], uint32(len(f)))
		h.Write(n[:])
		h.Write([]byte(f))
	}
	return hex.EncodeToString(h.Sum(nil)[:16]), nil
}
