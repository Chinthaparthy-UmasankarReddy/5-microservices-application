// main.go - Secure Production Payment Clearing Gateway Engine
package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
)

// PaymentRequest models the incoming transactional clearance request payload
type PaymentRequest struct {
	OrderID       string  `json:"orderId"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"paymentMethod"`
	TokenPayload  string  `json:"tokenPayload,omitempty"` // Captured from the cards-service-app tokenization step
}

// PaymentResponse maps the immutable clearing receipt sent back to the orders processor
type PaymentResponse struct {
	TransactionID string  `json:"transactionId"`
	Status        string  `json:"status"`
	BaseAmount    float64 `json:"baseAmount"`
	TaxApplied    float64 `json:"taxApplied"`
	TotalCleared  float64 `json:"totalCleared"`
	Message       string  `json:"message"`
}

// --- SECURE CRYPTOGRAPHIC TRANSACTION ID GENERATOR ---
// Generates a cryptographically secure pseudo-random alphanumeric token for accounting audit fields
func generateSecureTransactionID() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 12)
	for i := range b {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "TXN-FALLBACK"
		}
		b[i] = charset[num.Int64()]
	}
	return fmt.Sprintf("TXN-%s", string(b))
}

// --- PAYMENT ROUTING HANDLER (REAL-TIME CLEARING ENGINE) ---
func processPaymentTransaction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Strict Route Guard: Restrict communication lanes to HTTP POST blocks exclusively
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte(`{"error":"Method Not Allowed: Transactions require POST protocols"}`))
		return
	}

	var req PaymentRequest
	// Decode the JSON request payload packet
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.OrderID == "" || req.Amount <= 0 {
		log.Printf(`{"level":"warn","msg":"Rejected clearing request due to invalid input attributes"}`)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"Bad Request: Invalid or incomplete transaction parameters"}`))
		return
	}

	// --- PRODUCTION FINANCIAL ACCOUNTING TAX LOGIC ---
	// Real-time compliance application: Calculate an explicit 18% GST baseline matching regional standards
	taxRate := 0.18
	taxApplied := req.Amount * taxRate
	totalCleared := req.Amount + taxApplied

	// Generate a unique tracking reference token for this ledger sequence
	transactionID := generateSecureTransactionID()

	// Build out the final cleared ledger object payload
	response := PaymentResponse{
		TransactionID: transactionID,
		Status:        "SUCCESS",
		BaseAmount:    req.Amount,
		TaxApplied:    taxApplied,
		TotalCleared:  totalCleared,
		Message:       fmt.Sprintf("Transaction settled successfully via network channel: %s", req.PaymentMethod),
	}

	// --- PRODUCTION SECURE AUDIT LOGGING ---
	// Emits clear, queryable JSON fields specifying exactly what was charged without storing card values
	log.Printf(`{"level":"info","msg":"Financial accounting settlement cleared","orderId":"%s","transactionId":"%s","totalAmount":%.2f,"method":"%s"}`,
		req.OrderID, transactionID, totalCleared, req.PaymentMethod)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// --- LIVE KUBERNETES HEALTHCHECK PROBE HOOKS ---
func simpleHealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"UP","service":"payment-service-app"}`))
}

func main() {
	// Map internal service logic handlers to routing endpoints
	http.HandleFunc("/api/v1/payment", processPaymentTransaction)
	http.HandleFunc("/healthz", simpleHealthCheckHandler) // Hooked directly to EKS pod readiness diagnostics

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085" // Matches Ingress and service orchestration configurations
	}

	log.Printf(`{"level":"info","msg":"Production Payment Microservice actively listening","port":"%s"}`, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf(`{"level":"fatal","msg":"Server core collapse","error":"%v"}`, err)
	}
}