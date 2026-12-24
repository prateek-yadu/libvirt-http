package models

type InMemoryDB struct {
	Domain    string
	Type      string
	CreatedAt string
	UpdatedAt string
	Status    string
	Err       any
}

type DBAddr struct {
	DB *map[string]*InMemoryDB
}
