package repository

import (
	"context"
	"errors"

	"paygate/internal/entity"

	"gorm.io/gorm"
)

type paymentMethodRepository struct{}

func NewPaymentMethodRepository() PaymentMethodRepository {
	return &paymentMethodRepository{}
}

func (r *paymentMethodRepository) FindByCode(ctx context.Context, db *gorm.DB, code string) (*entity.PaymentMethodMaster, error) {
	var method entity.PaymentMethodMaster
	if err := db.WithContext(ctx).Where("code = ?", code).First(&method).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &method, nil
}

func (r *paymentMethodRepository) FindActivePaymentMethods(ctx context.Context, db *gorm.DB) ([]entity.PaymentMethodMaster, error) {
	methods := make([]entity.PaymentMethodMaster, 0)
	err := db.WithContext(ctx).
		Where("is_active = ? AND method_type <> ?", true, "TRANSFER").
		Order("code ASC").
		Find(&methods).Error
	return methods, err
}
