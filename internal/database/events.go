package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type EventModel struct {
	db *sql.DB
}
type Event struct {
	ID          int       `json:"id" `
	OwnerID     int       `json:"owner_id"`
	Name        string    `json:"name" binding:"required,min=3,max=100"`
	Description string    `json:"description" binding:"required"`
	Date        time.Time `json:"date" binding:"required"`
	Location    string    `json:"location" binding:"required"`
}
// 
func (m *EventModel) Insert(event *Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "INSERT INTO events (owner_id, name, description, date, location) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	err := m.db.QueryRowContext(ctx, query, event.OwnerID, event.Name, event.Description, event.Date, event.Location).Scan(&event.ID)

	return err
}
func (m *EventModel) Get(id int) (*Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT * FROM events WHERE id = ?"
	row := m.db.QueryRowContext(ctx, query, id)
	var event Event
	err := row.Scan(&event.ID, &event.OwnerID, &event.Name, &event.Description, &event.Date, &event.Location)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &event, nil
}
func (m *EventModel) Update(id int, event *Event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "UPDATE events SET owner_id = ?, name = ?, description = ?, date = ?, location = ? WHERE id = ?"
	_, err := m.db.ExecContext(ctx, query, event.OwnerID, event.Name, event.Description, event.Date, event.Location, id)
	return err
}
func (m *EventModel) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "DELETE FROM events WHERE id = ?"
	_, err := m.db.ExecContext(ctx, query, id)
	return err

}
func (m *EventModel) GetAll() ([]*Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT * FROM events"
	rows, err := m.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.OwnerID, &event.Name, &event.Description, &event.Date, &event.Location); err != nil {
			fmt.Printf("Error scanning row: %v\n", err) // Log the error()
			return nil, err
		}
		events = append(events, &event)
	}
	if err := rows.Err(); err != nil {
		fmt.Printf("Error iterating rows: %v\n", err) // Log the error()
		return nil, err
	}
	return events, nil
}
