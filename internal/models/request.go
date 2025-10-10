package models

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateVoucherRequest struct {
	Code     string  `json:"code"`
	Discount float64 `json:"discount"`
	Expiry   string  `json:"expiry"`
}
