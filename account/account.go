package account

import "fmt"

type BankAccount struct {
	Name    string	`json:"name"`
	Balance float64	`json:"balance"`
	ID 		string	`json:"id"`
}

func (account *BankAccount) Deposit(amount float64) {
	if amount > 0 {
		account.Balance += amount
	} else {
		fmt.Println("O valor do depósito deve ser positivo.")
	}
}

func (account *BankAccount) Withdraw(amount float64) {
	if amount > 0 && amount <= account.Balance {
		account.Balance -= amount
	} else {
		fmt.Println("Saldo insuficiente.")
	}
}

func (account *BankAccount) Transfer(destination *BankAccount, amount float64) {
	if amount > 0 && amount <= account.Balance {
		account.Balance -= amount
		destination.Balance += amount
	} else {
		fmt.Println("Saldo insuficiente para transferência.")
	}
}

func (account BankAccount) ShowBalance() {
	fmt.Printf("Account: %s, Balance: %.2f\n", account.Name, account.Balance)
}
