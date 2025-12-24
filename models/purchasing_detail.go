package models

type PurchasingDetail struct {
	ID           uint `json:"id"`
	PurchasingID uint `json:"purchasing_id"`
	ItemID       uint `json:"item_id"`
	Qty          int  `json:"qty"`
	SubTotal     int  `json:"sub_total"`
}
