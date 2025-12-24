package models

type Purchasing struct {
	ID         uint `json:"id"`
	SupplierID uint `json:"supplier_id"`
	UserID     uint `json:"user_id"`
	GrandTotal int  `json:"grand_total"`
}
