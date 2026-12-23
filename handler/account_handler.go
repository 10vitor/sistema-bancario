package handler

import (
	"net/http"
	"encoding/json"
	"github.com/10vitor/sistema-bancario/account"
	
)
	

func AccountsHandler(accounts []*account.BankAccount) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}


	w.Header().Set("Content-Type", "application/json")


	json.NewEncoder(w).Encode(accounts)
	
	}
}