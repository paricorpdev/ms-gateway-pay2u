package constants

const (
	LocalsRequestID       = "requestId"
	LocalsLogger          = "logger"
	LocalsTransactionID   = "transactionId"
	LocalsMerchant        = "merchant"
	LocalsMerchantCode    = "merchantCode"
	LocalsDashboardRoles  = "dashboardRoles"
	LocalsDashboardUserID = "dashboardUserId"
)

const HeaderRequestID = "X-Request-Id"
const HeaderAPIKey = "X-API-Key"

const (
	DashboardRoleAdmin      = "ROLE_ADMIN"
	DashboardRoleSuperAdmin = "ROLE_SUPER_ADMIN"
)

const (
	StatusSuccess = "success"
	StatusError   = "error"
)

const (
	TransactionStatusPending = "PENDING"
	TransactionStatusSuccess = "SUCCESS"
	TransactionStatusFailed  = "FAILED"
	TransactionStatusExpired = "EXPIRED"
	TransactionStatusRefund  = "REFUND"
	TransactionStatusProcess = "PROCESS"
)

const (
	CurrencyIDR = "IDR"
)

const PaymentMethodTransferTF = "TRANSFER_TF"

const (
	DisbursementStatusWaitingSettlement = "WAITING_SETTLEMENT"
	DisbursementStatusProcessing        = "PROCESSING"
	DisbursementStatusSuccess           = "SUCCESS"
	DisbursementStatusFailed            = "FAILED"
	DisbursementStatusCancelled         = "CANCELLED"
)

const (
	WebhookEventPaymentSuccess       = "payment.success"
	WebhookEventPaymentFailed        = "payment.failed"
	WebhookEventPaymentExpired       = "payment.expired"
	WebhookEventPaymentRefund        = "payment.refund"
	WebhookEventDisbursementSuccess  = "disbursement.success"
	WebhookEventDisbursementFailed   = "disbursement.failed"
	WebhookEventDisbursementReversed = "disbursement.reversed"
)

const (
	WebhookStatusPending = "PENDING"
	WebhookStatusSuccess = "SUCCESS"
	WebhookStatusFailed  = "FAILED"
)
