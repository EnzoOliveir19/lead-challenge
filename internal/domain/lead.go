package domain

type Lead struct {
	ID        int    `json:"id"`
	Nome      string `json:"nome"`
	Email     string `json:"email"`
	Telefone  string `json:"telefone"`
	VehicleID int    `json:"vehicle_id"`
}
