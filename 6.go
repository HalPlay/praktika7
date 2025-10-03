package main

import "fmt"

type EventBus struct {
	subscribers map[string][]func(interface{})
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]func(interface{})),
	}
}

func (eb *EventBus) Subscribe(event string, handler func(interface{})) {
	eb.subscribers[event] = append(eb.subscribers[event], handler)
}

func (eb *EventBus) Publish(event string, data interface{}) {
	handlers, exists := eb.subscribers[event]
	if !exists {
		return
	}

	for _, handler := range handlers {
		handler(data)
	}
}

func main() {
	bus := NewEventBus()

	bus.Subscribe("сообщение", func(data interface{}) {
		fmt.Println("получено сообщение:", data)
	})

	bus.Subscribe("ошибка", func(data interface{}) {
		fmt.Println("ошибка:", data)
	})

	bus.Subscribe("сообщение", func(data interface{}) {
		fmt.Println("второй обработчик для сообщения:", data)
	})

	bus.Publish("сообщение", "Привет мир")
	bus.Publish("ошибка", "Файл не найден")
	bus.Publish("новость", "Это не будет обработано")
}
