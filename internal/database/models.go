package database

import (
	"database/sql"
)

type Models struct {
	Events   EventModel
	Attendees   AttendeesModel
	Users       UserModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Events:      EventModel{db: db},
		Attendees: AttendeesModel{db: db},
		Users:       UserModel{db: db},
	}
}
