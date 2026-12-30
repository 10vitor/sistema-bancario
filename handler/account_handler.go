package handler

import (
	"net/http"
	"encoding/json"
	"github.com/10vitor/sistema-bancario/account"
	"github.com/google/uuid"
	
)
	

func AccountsHandler(accounts *[]*account.BankAccount) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	

	w.Header().Set("Content-Type", "application/json")

	// LISTAR CONTAS
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(*accounts)

	// CRIAR CONTAS
	case http.MethodPost:
	var newAccount account.BankAccount

	err := json.NewDecoder(r.Body).Decode(&newAccount)

	if err != nil {
    	http.Error(w, "JSON inválido", http.StatusBadRequest)
    	return
	}

	if newAccount.Name == "" || newAccount.Balance < 0 {
		http.Error(w, "Dados da conta inválidos", http.StatusBadRequest)
		return
	}

	newAccount.ID = uuid.NewString()

	*accounts = append(*accounts, &newAccount)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newAccount)

		}
	}
}

func AccountByIDHandler(accounts *[]*account.BankAccount) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

	id := r.PathValue("id")

		for _, acc := range *accounts {
			if acc.ID == id {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(acc)
				return
				}
			}

			http.Error(w, "Conta não encontrada", http.StatusNotFound)	
	}
}

func DepositHandler(accounts *[]*account.BankAccount) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		id := r.PathValue("id")

		for _, acc := range *accounts {
			if acc.ID == id {
				var request struct {
					Amount float64 `json:"amount"`
				}

				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, "JSON inválido", http.StatusBadRequest)
    			return
				}

				if request.Amount <= 0 {
    			http.Error(w, "Valor do depósito inválido", http.StatusBadRequest)
    			return
				}
				
				acc.Deposit(request.Amount)

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(acc)
				return
			}
		}
    }
}

func WithdrawHandler(accounts *[]*account.BankAccount) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
    	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    	return
		}
		id := r.PathValue("id")

		for _, acc := range *accounts {
			if acc.ID == id {
				var request struct {
    				Amount float64 `json:"amount"`
				}

				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
    			http.Error(w, "JSON inválido", http.StatusBadRequest)
    			return

				}

				if request.Amount <= 0 {
    			http.Error(w, "Valor do saque inválido", http.StatusBadRequest)
    			return

				}

				if request.Amount > acc.Balance {
    			http.Error(w, "Saldo insuficiente", http.StatusBadRequest)
    			return
				}

				acc.Withdraw(request.Amount)

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(acc)
				return
			}
		}

		http.Error(w, "Conta não encontrada", http.StatusNotFound)

    }
}