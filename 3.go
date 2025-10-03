package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type User struct {
	Username string
	Email    string
	Password string
}

func (u *User) SetPassword(password string) {
	hash := sha256.Sum256([]byte(password))
	u.Password = hex.EncodeToString(hash[:])
}

func (u *User) VerifyPassword(password string) bool {
	hash := sha256.Sum256([]byte(password))
	hashedPassword := hex.EncodeToString(hash[:])
	return u.Password == hashedPassword
}

func main() {
	user := User{
		Username: "Aleksey Shevstov",
		Email:    "aitipedia@mail.com",
	}

	user.SetPassword("jolydolf")
	fmt.Println("Пользователь создан:")
	fmt.Println("Логин:", user.Username)
	fmt.Println("Почта:", user.Email)
	fmt.Println("Хэш пароля:", user.Password)

	fmt.Println("\nПроверка пароля:")
	fmt.Println("Пароль 'moyparol123':", user.VerifyPassword("moyparol123"))
	fmt.Println("Пароль 'nepravilniy':", user.VerifyPassword("nepravilniy"))
	fmt.Println("Пароль '123456':", user.VerifyPassword("123456"))
}
