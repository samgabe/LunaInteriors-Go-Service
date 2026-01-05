package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

const baseURL = "http://localhost:8080/api/v1/payments"

// Replace with a valid JWT token from FastAPI
var jwtToken = os.Getenv("FASTAPI_JWT")

type PaymentRequest struct {
	InvoiceID string  `json:"invoice_id"`
	UserID    string  `json:"user_id"`
	Amount    float64 `json:"amount"`
	Status    string  `json:"status,omitempty"`
}

type PaymentResponse struct {
	ID        string  `json:"id"`
	InvoiceID string  `json:"invoice_id"`
	UserID    string  `json:"user_id"`
	Amount    float64 `json:"amount"`
	Status    string  `json:"status"`
}

func main() {
	if jwtToken == "" {
		fmt.Println("Please set FASTAPI_JWT environment variable")
		return
	}

	// 1️⃣ Create a payment
	newPayment := PaymentRequest{
		InvoiceID: "11111111-1111-1111-1111-111111111111",
		UserID:    "22222222-2222-2222-2222-222222222222",
		Amount:    150.75,
	}

	body, _ := json.Marshal(newPayment)
	req, _ := http.NewRequest("POST", baseURL+"/", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+jwtToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	respBody, _ := ioutil.ReadAll(resp.Body)
	fmt.Println("Create Payment Response:", string(respBody))

	// Extract payment ID from response
	var created PaymentResponse
	json.Unmarshal(respBody, &created)

	// 2️⃣ Get payment by ID
	getReq, _ := http.NewRequest("GET", baseURL+"/"+created.ID, nil)
	getReq.Header.Set("Authorization", "Bearer "+jwtToken)

	getResp, err := client.Do(getReq)
	if err != nil {
		panic(err)
	}
	defer getResp.Body.Close()

	getRespBody, _ := ioutil.ReadAll(getResp.Body)
	fmt.Println("Get Payment Response:", string(getRespBody))
}
