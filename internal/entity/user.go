package entity

type User struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Company    string `json:"company"`
	IsProducer bool   `json:"is_producer"`
}
