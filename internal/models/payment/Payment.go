package payment

import "time"

type PaymentType string

const (
    PaymentTypeCard PaymentType = "card"
    PaymentTypePix  PaymentType = "pix"
)

type PaymentStatus string

const (
    StatusPending   PaymentStatus = "pending"
    StatusCompleted PaymentStatus = "completed"
    StatusFailed    PaymentStatus = "failed"
)

type Payment struct {
    ID          uint          `gorm:"primaryKey" json:"id"`
    Amount      float64       `json:"amount"`        // numeric, not string
    Status      PaymentStatus `json:"status"`        // pending, completed, failed
    Type        PaymentType   `json:"type"`          // card or pix
    PixKey      *string       `json:"pix_key,omitempty"` // optional, only for Pix
    CardNumber  *string       `json:"card_number,omitempty"` // optional, only for card
    CardHolder  *string       `json:"card_holder,omitempty"`
    CardExpMonth *int         `json:"card_exp_month,omitempty"`
    CardExpYear  *int         `json:"card_exp_year,omitempty"`
    CardCVV     *string       `json:"card_cvv,omitempty"`
    CreatedAt   time.Time     `json:"created_at"`
    UpdatedAt   time.Time     `json:"updated_at"`
}
