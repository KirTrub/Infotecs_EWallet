package models

type Wallet struct {
	Id      string  `json:"id"`
	Balance float64 `json:"balance"`
}

type Transaction struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
}

type Transaction_stamp struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
	Status string  `json:"status"`
}
