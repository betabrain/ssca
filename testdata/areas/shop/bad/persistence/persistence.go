// Package persistence stores records in memory: an adapter of the domain's repository.
package persistence

import (
	"errors"

	"shop/domain/repo"
)

// errFull is the error of a full store.
var errFull = errors.New("store full")

// Store keeps records in memory.
type Store struct{ records []repo.Record }

// NewStore returns an empty store.
func NewStore() *Store { return &Store{} }

// Save stores a record.
func (s *Store) Save(r repo.Record) error {
	if len(s.records) >= repo.MaxRecords || !allowed(r.Total) {
		return errFull
	}
	s.records = append(s.records, r)
	return nil
}
