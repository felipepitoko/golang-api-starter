package models

import "time"

type Banana struct {
	BananaID   int       `json:"banana_id"`
	BananaDesc string    `json:"banana_desc"`
	CreatedAt  time.Time `json:"created_at"`
}