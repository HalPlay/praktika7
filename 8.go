package main

import "fmt"

type Room struct {
	Number int
	Type   string
	Price  float64
	Booked bool
}

type Hotel struct {
	Name  string
	Rooms []Room
}

type Reservation struct {
	ID       int
	Guest    string
	Room     Room
	Duration int
}

func (h *Hotel) FindAvailableRooms() []Room {
	var available []Room
	for _, room := range h.Rooms {
		if !room.Booked {
			available = append(available, room)
		}
	}
	return available
}

func (h *Hotel) BookRoom(roomNumber int, guest string, duration int) (Reservation, bool) {
	for i := range h.Rooms {
		if h.Rooms[i].Number == roomNumber && !h.Rooms[i].Booked {
			h.Rooms[i].Booked = true
			reservation := Reservation{
				ID:       len(h.Rooms) + 1,
				Guest:    guest,
				Room:     h.Rooms[i],
				Duration: duration,
			}
			return reservation, true
		}
	}
	return Reservation{}, false
}

func (r *Reservation) CalculateTotal() float64 {
	return r.Room.Price * float64(r.Duration)
}

func main() {
	hotel := Hotel{
		Name: "Гранд Отель",
		Rooms: []Room{
			{Number: 101, Type: "стандарт", Price: 2500.0},
			{Number: 102, Type: "люкс", Price: 5000.0},
			{Number: 103, Type: "стандарт", Price: 2500.0},
		},
	}

	available := hotel.FindAvailableRooms()
	fmt.Println("Свободные комнаты:")
	for _, room := range available {
		fmt.Printf("Комната %d: %s - %.2f руб/ночь\n", room.Number, room.Type, room.Price)
	}

	reservation, ok := hotel.BookRoom(101, "Иван Петров", 3)
	if ok {
		fmt.Printf("\nБронь создана: %s, комната %d, %d ночей\n",
			reservation.Guest, reservation.Room.Number, reservation.Duration)
		fmt.Printf("Общая стоимость: %.2f руб\n", reservation.CalculateTotal())
	}

	availableAfter := hotel.FindAvailableRooms()
	fmt.Println("\nСвободные комнаты после брони:")
	for _, room := range availableAfter {
		fmt.Printf("Комната %d: %s - %.2f руб/ночь\n", room.Number, room.Type, room.Price)
	}
}
