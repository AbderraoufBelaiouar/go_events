package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type AttendeesModel struct {
	db *sql.DB
}
type Attendee struct {
	ID      int `json:"id" `
	EventID int `json:"event_id" `
	UserID  int `json:"user_id" `
}
func (m *AttendeesModel) Insert(attendee *Attendee) error {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := "INSERT INTO attendances (event_id, user_id) VALUES ($1, $2) RETURNING id"
	err:= m.db.QueryRowContext(ctx, query, attendee.EventID, attendee.UserID).Scan(&attendee.ID)
	fmt	.Println("rerr:", err)
	return err
}
func (m *AttendeesModel) GetByEventID(eventID int) ([]*User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := "SELECT u.id,u.name, u.email FROM users u JOIN attendances a ON u.id = a.user_id WHERE a.event_id = $1"
	rows, err := m.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var attendees []*User
	for rows.Next() {
		var attendee User
		if err := rows.Scan(&attendee.ID, &attendee.Name, &attendee.Email); err != nil {
			return nil, err
		}
		attendees = append(attendees, &attendee)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return attendees, nil
}
func (m *AttendeesModel) DeleteByEventID(EventID int, UserID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := "DELETE FROM attendances WHERE event_id = $1 AND user_id = $2"
	_, err := m.db.ExecContext(ctx, query, EventID, UserID)
	return err
}
func (m *AttendeesModel) GetEventsByAttendee(UserID int) ([]*Event, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := "SELECT e.id, e.owner_id, e.name, e.description, e.date, e.location FROM events e JOIN attendances a ON e.id = a.event_id WHERE a.user_id = $1"
	rows, err := m.db.QueryContext(ctx, query, UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []*Event
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.OwnerID, &event.Name, &event.Description, &event.Date, &event.Location); err != nil {
			return nil, err
		}
		events = append(events, &event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}