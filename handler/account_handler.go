package handler

import (
	"net/http"
	"encoding/json"
	"github.com/10vitor/sistema-bancario/account"
	"github.com/google/uuid"
	
)
	

func AccountsHandler(accounts []*account.BankAccount) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}


	w.Header().Set("Content-Type", "application/json")


	switch r.Method {
	case http.MethodGet:
	// LISTAR CONTAS
		json.NewEncoder(w).Encode(accounts)
	
	case http.MethodPost:
	var newAccount account.BankAccount

	err := json.NewDecoder(r.Body).Decode(&newAccount)

	if err != nil {
    	http.Error(w, "JSON inválido", http.StatusBadRequest)
    	return
	}

	newAccount.ID = uuid.NewString()

	// CRIAR CONTAS

	}
}
}