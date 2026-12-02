package entity

import "time"

type PaymentMethodMaster struct {
	Code               string    `gorm:"primaryKey;size:50" json:"code"`
	DisplayName        string    `gorm:"size:100;not null" json:"display_name"`
	Provider           string    `gorm:"size:50;not null" json:"provider"`
	MethodType         string    `gorm:"size:20;not null" json:"method_type"`
	ProviderMethodCode string    `gorm:"size:100;not null" json:"provider_method_code"`
	FeeType            string    `gorm:"size:20;not null" json:"fee_type"`
	FeeValue           float64   `gorm:"type:numeric(18,6);not null" json:"fee_value"`
	MinAmount          int64     `gorm:"column:min_amount;not null;default:1" json:"min_amount"`
	MaxAmount          *int64    `gorm:"column:max_amount" json:"max_amount,omitempty"`
	IsActive           bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt          time.Time `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time `gorm:"not null;default:now()" json:"updated_at"`
}

func (PaymentMethodMaster) TableName() string { return "payment_method_masters" }
