package handlers

import (
	"bank-api/internal/repositories"
	"bank-api/internal/services"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func setupRouter() (*mux.Router, *Handler) {
	accountRepo := repositories.NewMemoryAccountRepository()
	accountService := services.NewAccountService(accountRepo)
	h := &Handler{AccountService: accountService}

	r := mux.NewRouter()
	r.HandleFunc("/reset", h.Reset).Methods("POST")
	r.HandleFunc("/balance", h.Balance).Methods("GET")
	r.HandleFunc("/event", h.Event).Methods("POST")

	return r, h
}

func TestReset(t *testing.T) {
	router, _ := setupRouter()

	req, err := http.NewRequest("POST", "/reset", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := "OK"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestGetBalanceNonExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	req, err := http.NewRequest("GET", "/balance?account_id=1234", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}

	expected := "0"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestCreateAccountWithInitialBalance(t *testing.T) {
	router, _ := setupRouter()

	payload := map[string]interface{}{
		"type":        "deposit",
		"destination": "100",
		"amount":      10,
	}
	jsonPayload, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}

	destination := response["destination"].(map[string]interface{})
	if destination["id"] != "100" {
		t.Errorf("expected destination id to be 100, got %v", destination["id"])
	}
	if destination["balance"] != float64(10) {
		t.Errorf("expected destination balance to be 10, got %v", destination["balance"])
	}
}

func TestDepositIntoExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	// Primeiro depósito para criar a conta
	payload1 := map[string]interface{}{
		"type":        "deposit",
		"destination": "100",
		"amount":      10,
	}
	jsonPayload1, _ := json.Marshal(payload1)

	req1, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload1))
	req1.Header.Set("Content-Type", "application/json")
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req1)

	// Segundo depósito na mesma conta
	payload2 := map[string]interface{}{
		"type":        "deposit",
		"destination": "100",
		"amount":      10,
	}
	jsonPayload2, _ := json.Marshal(payload2)

	req2, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload2))
	req2.Header.Set("Content-Type", "application/json")
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)

	if status := rr2.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var response map[string]interface{}
	err := json.Unmarshal(rr2.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}

	destination := response["destination"].(map[string]interface{})
	if destination["id"] != "100" {
		t.Errorf("expected destination id to be 100, got %v", destination["id"])
	}
	if destination["balance"] != float64(20) {
		t.Errorf("expected destination balance to be 20, got %v", destination["balance"])
	}
}

func TestGetBalanceExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	// Criar a conta primeiro
	payload := map[string]interface{}{
		"type":        "deposit",
		"destination": "100",
		"amount":      20,
	}
	jsonPayload, _ := json.Marshal(payload)

	req1, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload))
	req1.Header.Set("Content-Type", "application/json")
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req1)

	// Verificar saldo
	req2, err := http.NewRequest("GET", "/balance?account_id=100", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)

	if status := rr2.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := "20"
	if rr2.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr2.Body.String(), expected)
	}
}

func TestWithdrawFromNonExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	payload := map[string]interface{}{
		"type":   "withdraw",
		"origin": "200",
		"amount": 10,
	}
	jsonPayload, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}

	expected := "0"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestWithdrawFromExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	// Criar conta com saldo inicial
	payload1 := map[string]interface{}{
		"type":        "deposit",
		"destination": "100",
		"amount":      20,
	}
	jsonPayload1, _ := json.Marshal(payload1)

	req1, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload1))
	req1.Header.Set("Content-Type", "application/json")
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req1)

	// Sacar da conta
	payload2 := map[string]interface{}{
		"type":   "withdraw",
		"origin": "100",
		"amount": 5,
	}
	jsonPayload2, _ := json.Marshal(payload2)

	req2, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload2))
	req2.Header.Set("Content-Type", "application/json")
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)

	if status := rr2.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var response map[string]interface{}
	err := json.Unmarshal(rr2.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}

	origin := response["origin"].(map[string]interface{})
	if origin["id"] != "100" {
		t.Errorf("expected origin id to be 100, got %v", origin["id"])
	}
	if origin["balance"] != float64(15) {
		t.Errorf("expected origin balance to be 15, got %v", origin["balance"])
	}
}

func TestTransferFromExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	// Criar conta de origem com saldo inicial
	payload1 := map[string]interface{}{
		"type":        "deposit",
		"destination": "100",
		"amount":      15,
	}
	jsonPayload1, _ := json.Marshal(payload1)

	req1, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload1))
	req1.Header.Set("Content-Type", "application/json")
	rr1 := httptest.NewRecorder()
	router.ServeHTTP(rr1, req1)

	// Transferir para conta de destino
	payload2 := map[string]interface{}{
		"type":        "transfer",
		"origin":      "100",
		"amount":      15,
		"destination": "300",
	}
	jsonPayload2, _ := json.Marshal(payload2)

	req2, _ := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload2))
	req2.Header.Set("Content-Type", "application/json")
	rr2 := httptest.NewRecorder()
	router.ServeHTTP(rr2, req2)

	if status := rr2.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var response map[string]interface{}
	err := json.Unmarshal(rr2.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}

	origin := response["origin"].(map[string]interface{})
	if origin["id"] != "100" {
		t.Errorf("expected origin id to be 100, got %v", origin["id"])
	}
	if origin["balance"] != float64(0) {
		t.Errorf("expected origin balance to be 0, got %v", origin["balance"])
	}

	destination := response["destination"].(map[string]interface{})
	if destination["id"] != "300" {
		t.Errorf("expected destination id to be 300, got %v", destination["id"])
	}
	if destination["balance"] != float64(15) {
		t.Errorf("expected destination balance to be 15, got %v", destination["balance"])
	}
}

func TestTransferFromNonExistingAccount(t *testing.T) {
	router, _ := setupRouter()

	payload := map[string]interface{}{
		"type":        "transfer",
		"origin":      "200",
		"amount":      15,
		"destination": "300",
	}
	jsonPayload, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", "/event", bytes.NewBuffer(jsonPayload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}

	expected := "0"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}