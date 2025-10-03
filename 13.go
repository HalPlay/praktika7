package main

import (
	"fmt"
	"time"
)

type Event struct {
	ID           int
	Title        string
	Description  string
	Date         time.Time
	Location     string
	MaxAttendees int
	Attendees    []string
}

type EventManager struct {
	Events []Event
	nextID int
}

func (em *EventManager) CreateEvent(title, description, location string, date time.Time, maxAttendees int) {
	event := Event{
		ID:           em.nextID,
		Title:        title,
		Description:  description,
		Date:         date,
		Location:     location,
		MaxAttendees: maxAttendees,
	}
	em.Events = append(em.Events, event)
	em.nextID++
}

func (em *EventManager) RegisterAttendee(eventID int, name string) bool {
	for i := range em.Events {
		if em.Events[i].ID == eventID {
			if len(em.Events[i].Attendees) < em.Events[i].MaxAttendees {
				em.Events[i].Attendees = append(em.Events[i].Attendees, name)
				return true
			}
		}
	}
	return false
}

func (em *EventManager) CancelRegistration(eventID int, name string) bool {
	for i := range em.Events {
		if em.Events[i].ID == eventID {
			for j, attendee := range em.Events[i].Attendees {
				if attendee == name {
					em.Events[i].Attendees = append(em.Events[i].Attendees[:j], em.Events[i].Attendees[j+1:]...)
					return true
				}
			}
		}
	}
	return false
}

func (em *EventManager) GetUpcomingEvents() []Event {
	var upcoming []Event
	now := time.Now()
	for _, event := range em.Events {
		if event.Date.After(now) {
			upcoming = append(upcoming, event)
		}
	}
	return upcoming
}

func main() {
	manager := EventManager{}

	manager.CreateEvent("Конференция", "IT конференция", "Москва", time.Now().AddDate(0, 0, 7), 100)
	manager.CreateEvent("Встреча", "Встреча клуба", "СПб", time.Now().AddDate(0, 0, 3), 20)

	manager.RegisterAttendee(1, "Иван")
	manager.RegisterAttendee(1, "Петр")
	manager.RegisterAttendee(2, "Мария")

	upcoming := manager.GetUpcomingEvents()
	fmt.Println("Предстоящие мероприятия:")
	for _, event := range upcoming {
		fmt.Printf("%s: %s (%d/%d участников)\n", event.Title, event.Location, len(event.Attendees), event.MaxAttendees)
	}

	manager.CancelRegistration(1, "Иван")

	fmt.Println("После отмены регистрации:")
	for _, event := range manager.Events {
		fmt.Printf("%s: %d участников\n", event.Title, len(event.Attendees))
	}
}
