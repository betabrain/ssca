package domain

// Repository stores entities.
type Repository interface {
	Save(e Entity) error
}

// Entity is a thing to store.
type Entity struct{}
