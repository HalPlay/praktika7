package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	accountNumber string
	holderName    string
	balance       float64
}

func (acc *BankAccount) Deposit(amount float64) {
	acc.balance += amount
}

func (acc *BankAccount) Withdraw(amount float64) error {
	if amount > acc.balance {
		return errors.New("недостаточно средств на счете")
	}
	acc.balance -= amount
	return nil
}

func (acc *BankAccount) GetBalance() float64 {
	return acc.balance
}

func main() {

	account := BankAccount{
		accountNumber: "1",
		holderName:    "Егор Летов",
		balance:       1000.0,
	}

	fmt.Printf("создан аккаунт: %s, владелец: %s\n",
		account.accountNumber, account.holderName)
	fmt.Printf("баланс: %.2f\n", account.GetBalance())

	account.Deposit(500.0)
	fmt.Printf("после пополнения на 500: %.2f\n", account.GetBalance())

	err := account.Withdraw(300.0)
	if err != nil {
		fmt.Println("ошибка при снятии:", err)
	} else {
		fmt.Printf("после снятия 300: %.2f\n", account.GetBalance())
	}

	err = account.Withdraw(2000.0)
	if err != nil {
		fmt.Println("ошибка при снятии:", err)
	} else {
		fmt.Printf("после снятия 2000: %.2f\n", account.GetBalance())
	}

	fmt.Printf("баланс: %.2f\n", account.GetBalance())
}
