// Package repo is the port through which the domain stores orders.
package repo

// Record is an order as stored.
type Record struct {
	ID    string
	Total int
}

// Repository stores records.
type Repository interface {
	Save(r Record) error
}

// MaxRecords is how many records a repository holds.
const MaxRecords = 100
