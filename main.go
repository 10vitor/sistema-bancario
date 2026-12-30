package main

import (
	"fmt"
	"github.com/10vitor/sistema-bancario/account"
	"github.com/google/uuid"
	"net/http"
	"github.com/10vitor/sistema-bancario/handler"
	"log"
)

func main() {
	account1 := account.BankAccount{
		Name:    "Vitor",
		Balance: 1000,
		ID :      uuid.NewString(),
	}
	
	account2 := account.BankAccount{
		Name:    "Gabriel",
		Balance: 500,
		ID :      uuid.NewString(),
	}

	accounts := []*account.BankAccount{
		&account1,
		&account2,
	}

	http.HandleFunc("/accounts", handler.AccountsHandler(&accounts))

	http.HandleFunc("/accounts/{id}", handler.AccountByIDHandler(&accounts))

	http.HandleFunc("/accounts/{id}/deposit", handler.DepositHandler(&accounts))
	
	http.HandleFunc("/accounts/{id}/withdraw", handler.WithdrawHandler(&accounts))
	
	//account1.ShowBalance()

	fmt.Println("ID antes:", account1.ID)

	account1.Deposit(500)
	
	fmt.Println("ID depois:", account1.ID)

	//account1.Withdraw(300)
	//account1.ShowBalance()

	account1.Transfer(&account2, 500)
	fmt.Println("Tranferência de 500 da conta 1 para a conta 2 realizada com sucesso.")
	fmt.Println("Saldo final da conta 1:", account1.Balance)
	fmt.Println("Saldo final da conta 2:", account2.Balance)

	fmt.Println("ID de Vitor:", account1.ID)
	fmt.Println("ID de Gabriel:", account2.ID)

	//fmt.Println("Saldo final:", account1.Balance)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
