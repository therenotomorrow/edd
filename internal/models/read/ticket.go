package read

import "time"

type Ticket struct {
	PrintedAt       time.Time `json:"printed_at"`
	ReceiptIssuedAt time.Time `json:"receipt_issued_at"`
	ConfirmedAt     time.Time `json:"confirmed_at"`
	RefundedAt      time.Time `json:"refunded_at"`
	PriceAmount     string    `json:"price_amount"`
	PriceCurrency   string    `json:"price_currency"`
	CustomerEmail   string    `json:"customer_email"`
	PrintedFileName string    `json:"printed_file_name"`
	ReceiptNumber   string    `json:"receipt_number"`
}
