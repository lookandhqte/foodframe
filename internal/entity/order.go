package entity

type Order struct {
	ID         int        `json:"id"`
	Products   *[]Product `json:"products"`
	Status     string     `json:"status"`
	CustomerID int        `json:"customer_id"`
	Price      int        `json:"price"`
	Date       string     `json:"date"`
}
