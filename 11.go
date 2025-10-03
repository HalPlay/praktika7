package main

import "fmt"

type ContactInfo struct {
	Type  string
	Value string
}

type Contact struct {
	ID    int
	Name  string
	Infos []ContactInfo
}

type ContactManager struct {
	Contacts []Contact
	nextID   int
}

func (cm *ContactManager) AddContact(name string) {
	contact := Contact{
		ID:   cm.nextID,
		Name: name,
	}
	cm.Contacts = append(cm.Contacts, contact)
	cm.nextID++
}

func (cm *ContactManager) AddContactInfo(contactID int, infoType string, value string) {
	for i := range cm.Contacts {
		if cm.Contacts[i].ID == contactID {
			info := ContactInfo{
				Type:  infoType,
				Value: value,
			}
			cm.Contacts[i].Infos = append(cm.Contacts[i].Infos, info)
			return
		}
	}
}

func (cm *ContactManager) FindByName(name string) []Contact {
	var result []Contact
	for _, contact := range cm.Contacts {
		if contact.Name == name {
			result = append(result, contact)
		}
	}
	return result
}

func (cm *ContactManager) FindByInfoValue(value string) []Contact {
	var result []Contact
	for _, contact := range cm.Contacts {
		for _, info := range contact.Infos {
			if info.Value == value {
				result = append(result, contact)
				break
			}
		}
	}
	return result
}

func (cm *ContactManager) RemoveContact(contactID int) {
	for i, contact := range cm.Contacts {
		if contact.ID == contactID {
			cm.Contacts = append(cm.Contacts[:i], cm.Contacts[i+1:]...)
			return
		}
	}
}

func main() {
	manager := ContactManager{}

	manager.AddContact("Иван Иванов")
	manager.AddContact("Петр Петров")

	manager.AddContactInfo(1, "телефон", "89123456789")
	manager.AddContactInfo(1, "email", "ivan@mail.ru")
	manager.AddContactInfo(2, "телефон", "89987654321")
	manager.AddContactInfo(2, "адрес", "ул. Ленина, 123")

	ivanContacts := manager.FindByName("Иван Иванов")
	fmt.Println("найденные контакты по имени 'Иван Иванов':")
	for _, contact := range ivanContacts {
		fmt.Printf("ID: %d, Имя: %s\n", contact.ID, contact.Name)
		for _, info := range contact.Infos {
			fmt.Printf("  %s: %s\n", info.Type, info.Value)
		}
	}

	phoneContacts := manager.FindByInfoValue("89123456789")
	fmt.Println("\nнайденные контакты по номеру '89123456789':")
	for _, contact := range phoneContacts {
		fmt.Printf("ID: %d, Имя: %s\n", contact.ID, contact.Name)
	}

	manager.RemoveContact(1)

	fmt.Println("\nконтакты после удаления:")
	for _, contact := range manager.Contacts {
		fmt.Printf("ID: %d, Имя: %s\n", contact.ID, contact.Name)
		for _, info := range contact.Infos {
			fmt.Printf("  %s: %s\n", info.Type, info.Value)
		}
	}
}
