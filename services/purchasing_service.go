package services

import (
	"backend/models"
	"errors"

	"gorm.io/gorm"
)

type PurchaseDetailReq struct {
	ItemID uint `json:"item_id"`
	Qty    int  `json:"qty"`
}

func CreatePurchasing(
	db *gorm.DB,
	supplierID uint,
	userID uint,
	details []PurchaseDetailReq,
) (*models.Purchasing, error) {

	var result *models.Purchasing

	err := db.Transaction(func(tx *gorm.DB) error {

		// 1️⃣ Create purchasing header
		p := models.Purchasing{
			SupplierID: supplierID,
			UserID:     userID,
		}
		if err := tx.Create(&p).Error; err != nil {
			return err
		}

		// 2️⃣ Hitung grand total (PAKAI INT)
		grandTotal := 0

		for _, d := range details {
			var item models.Item
			if err := tx.First(&item, d.ItemID).Error; err != nil {
				return err
			}

			// validasi stock
			if item.Stock < d.Qty {
				return errors.New("stock not enough")
			}

			// hitung subtotal (INT * INT)
			subTotal := d.Qty * item.Price
			grandTotal += subTotal

			// 3️⃣ Create purchasing detail
			if err := tx.Create(&models.PurchasingDetail{
				PurchasingID: p.ID,
				ItemID:       item.ID,
				Qty:          d.Qty,
				SubTotal:     subTotal,
			}).Error; err != nil {
				return err
			}

			// 4️⃣ Update stock item
			item.Stock -= d.Qty
			if err := tx.Save(&item).Error; err != nil {
				return err
			}
		}

		// 5️⃣ Update grand total
		p.GrandTotal = grandTotal
		if err := tx.Save(&p).Error; err != nil {
			return err
		}

		result = &p
		return nil
	})

	// 6️⃣ Send webhook AFTER transaction success
	if err == nil {
		SendWebhook(result)
	}

	return result, err
}
