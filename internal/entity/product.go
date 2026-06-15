package entity

type Product struct {
	ID         int    `json:"id"`
	ProducerID int    `json:"producer_id"`
	Name       string `json:"name"`
	Producer   string `json:"producer"`
	Price      int    `json:"price"`
}
