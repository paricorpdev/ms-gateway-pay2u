package repository

import (
	"context"
	"time"

	"paygate/internal/entity"
	"paygate/internal/model/payload"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(ctx context.Context, db *gorm.DB, tx *entity.Transaction) error
	Save(ctx context.Context, db *gorm.DB, tx *entity.Transaction) error
	FindByID(ctx context.Context, db *gorm.DB, id uuid.UUID) (*entity.Transaction, error)
	FindByRequestID(ctx context.Context, db *gorm.DB, requestID string) (*entity.Transaction, error)
	FindByMerchantReff(ctx context.Context, db *gorm.DB, reff string) (*entity.Transaction, error)
	FindByMerchantAndReff(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, reff string) (*entity.Transaction, error)
	FindByMerchantAndID(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, id uuid.UUID) (*entity.Transaction, error)
	FindByProviderToken(ctx context.Context, db *gorm.DB, token string) (*entity.Transaction, error)
	FindByProviderTokenAndMerchantReff(ctx context.Context, db *gorm.DB, token, reff string) (*entity.Transaction, error)
	UpdateStatus(ctx context.Context, db *gorm.DB, id uuid.UUID, status string, updates map[string]any) error
	ExpirePendingTransactions(ctx context.Context, db *gorm.DB, limit int) ([]*entity.Transaction, error)
}

type CacheRepository interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
	AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	ReleaseLock(ctx context.Context, key string) error
}

type AuditLogRepository interface {
	SaveInbound(ctx context.Context, log *entity.InboundRequest) error
	SaveOutbound(ctx context.Context, log *entity.OutboundRequest) error
	DeleteInboundBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error)
	DeleteOutboundBefore(ctx context.Context, cutoff time.Time, limit int) (int64, error)
}

type MerchantRepository interface {
	Create(ctx context.Context, db *gorm.DB, merchant *entity.Merchant) error
	FindByID(ctx context.Context, db *gorm.DB, id uuid.UUID) (*entity.Merchant, error)
	FindByAPIKey(ctx context.Context, db *gorm.DB, apiKey string) (*entity.Merchant, error)
	FindByCode(ctx context.Context, db *gorm.DB, code string) (*entity.Merchant, error)
	FindAll(ctx context.Context, db *gorm.DB, request payload.MerchantListRequest) ([]*entity.Merchant, int64, error)
	Update(ctx context.Context, db *gorm.DB, id uuid.UUID, updates map[string]any) error
}

type PaymentMethodRepository interface {
	FindByCode(ctx context.Context, db *gorm.DB, code string) (*entity.PaymentMethodMaster, error)
	FindActivePaymentMethods(ctx context.Context, db *gorm.DB) ([]entity.PaymentMethodMaster, error)
}

type DisbursementRepository interface {
	Create(ctx context.Context, db *gorm.DB, disbursement *entity.Disbursement) error
	FindByMerchantAndTransactionID(ctx context.Context, db *gorm.DB, merchantID, transactionID uuid.UUID) (*entity.Disbursement, error)
	FindByMerchantAndRef(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, merchantRef string) (*entity.Disbursement, error)
	FindByMerchantAndRefForUpdate(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, merchantRef string) (*entity.Disbursement, error)
	FindByProviderTokenAndRef(ctx context.Context, db *gorm.DB, token, merchantRef string) (*entity.Disbursement, error)
	FindByProviderTokenAndRefForUpdate(ctx context.Context, db *gorm.DB, token, merchantRef string) (*entity.Disbursement, error)
	ListAdmin(ctx context.Context, db *gorm.DB, request payload.AdminDisbursementListRequest, merchantID *uuid.UUID, start, end *time.Time) ([]entity.Disbursement, int64, error)
	FindAdminByID(ctx context.Context, db *gorm.DB, id uuid.UUID, adminID *uuid.UUID) (*entity.Disbursement, error)
	Update(ctx context.Context, db *gorm.DB, id uuid.UUID, updates map[string]any) error
}

type WebhookDispatchRepository interface {
	CreateDispatch(ctx context.Context, db *gorm.DB, d *entity.WebhookDispatch) error
	ClaimDispatch(ctx context.Context, db *gorm.DB, id uuid.UUID, workerID string, lockDuration time.Duration) (bool, error)
	ReleaseDispatch(ctx context.Context, db *gorm.DB, id uuid.UUID, status string, attempts int, nextRetry *time.Time) error
	CreateDispatchLog(ctx context.Context, db *gorm.DB, l *entity.WebhookDispatchLog) error
	FindDispatchByID(ctx context.Context, db *gorm.DB, id uuid.UUID) (*entity.WebhookDispatch, error)
	FindRecoverableDispatches(ctx context.Context, db *gorm.DB, limit int) ([]*entity.WebhookDispatch, error)
	DeleteDispatchesBefore(ctx context.Context, db *gorm.DB, cutoff time.Time, limit int) (int64, error)
	DeleteDispatchLogsBefore(ctx context.Context, db *gorm.DB, cutoff time.Time, limit int) (int64, error)
}

var (
	_ TransactionRepository     = (*transactionRepository)(nil)
	_ CacheRepository           = (*redisRepository)(nil)
	_ AuditLogRepository        = (*auditLogRepository)(nil)
	_ MerchantRepository        = (*merchantRepository)(nil)
	_ PaymentMethodRepository   = (*paymentMethodRepository)(nil)
	_ DisbursementRepository    = (*disbursementRepository)(nil)
	_ WebhookDispatchRepository = (*webhookDispatchRepository)(nil)
)
