package api

import (
	"net/http"

	"github.com/DaniloBelem09/blink-gateway-payment/internal/models/payment"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Summary Criar um novo pagamento
// @Description Cria um novo pagamento com detalhes do Pix ou Cartão.
// @Tags Pagamentos
// @Accept json
// @Produce json
// @Param pagamento body payment.Payment true "Detalhes do pagamento"
// @Success 200 {object} payment.Payment "Pagamento criado com sucesso"
// @Failure 400 {object} payment.HTTPError "Payload de requisição inválido ou campos ausentes"
// @Failure 500 {object} payment.HTTPError "Falha ao salvar o pagamento"
// @Router /payments [post]
func CreatePayment(c *gin.Context, db *gorm.DB) {
	var req payment.Payment
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Definir status inicial
	req.Status = payment.StatusPending

	// Validação por tipo de pagamento
	switch req.Type {
	case payment.PaymentTypePix:
		if req.PixKey == nil || *req.PixKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "PixKey is required for Pix payments"})
			return
		}
	case payment.PaymentTypeCard:
		if req.CardNumber == nil || *req.CardNumber == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Card information is required for card payments"})
			return
		}
		if req.CardHolder == nil || *req.CardHolder == "" || req.CardCVV == nil || *req.CardCVV == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Incomplete card information"})
			return
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment type"})
		return
	}

	if err := db.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save payment"})
		return
	}

	c.JSON(http.StatusOK, req)
}

// @Summary Obter pagamento por ID
// @Description Recupera um pagamento por seu ID único.
// @Tags Pagamentos
// @Produce json
// @Param id path string true "ID do pagamento"
// @Success 200 {object} payment.Payment "Pagamento encontrado"
// @Failure 404 {object} payment.HTTPError "Pagamento não encontrado"
// @Failure 500 {object} payment.HTTPError "Falha ao consultar o pagamento"
// @Router /payments/{id} [get]
func GetPaymentByID(c *gin.Context, db *gorm.DB) {
	id := c.Param("id")
	var pay payment.Payment
	if err := db.First(&pay, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query payment"})
		return
	}
	c.JSON(http.StatusOK, pay)
}

// RegisterPaymentRoutes cria os endpoints de pagamento
func RegisterPaymentRoutes(r *gin.Engine, db *gorm.DB) {
	payments := r.Group("/payments")

	// Criar pagamento
	payments.POST("/", func(c *gin.Context) {
		CreatePayment(c, db)
	})

	// Consultar pagamento por ID
	payments.GET("/:id", func(c *gin.Context) {
		GetPaymentByID(c, db)
	})
}
