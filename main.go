package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"sorteio_samuel/internal/mercadopago"
	"sorteio_samuel/internal/raffle"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type ChooseNumberPixRequest struct {
	Number   int    `json:"number" binding:"required,gt=0"`
	Email    string `json:"email" binding:"required,email"`
	WhatsApp string `json:"whatsapp" binding:"required"`
}

type Server struct {
	mpClient    *mercadopago.Client
	raffleStore *raffle.Store
}

func NewServer(mpClient *mercadopago.Client, raffleStore *raffle.Store) *Server {
	return &Server{
		mpClient:    mpClient,
		raffleStore: raffleStore,
	}
}

func (s *Server) SetupRouter() *gin.Engine {
	r := gin.Default()

	// Middleware de CORS para permitir requisições do frontend React
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.GET("/health", s.handleHealth)
	r.GET("/api/numbers", s.handleListNumbers)

	// Checkout Transparente via Payments API (/v1/payments)
	r.POST("/api/payments/pix", s.handleCreatePixPayment)
	r.GET("/api/payments/:id", s.handleGetPaymentStatus)

	// Webhook do Mercado Pago (confirma pagamento de Payment e marca número como PAGO)
	r.POST("/api/webhooks/mercadopago", s.handleWebhook)
	r.POST("/", s.handleWebhook)

	// Endpoints de Loja e Caixa (In-Person QR Code / Stores & POS)
	r.POST("/api/stores", s.handleCreateStore)
	r.POST("/api/pos", s.handleCreatePOS)

	return r
}

func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":                    "ok",
		"mp_access_token_present":   s.mpClient.AccessToken != "" && !strings.Contains(s.mpClient.AccessToken, "coloque_seu"),
		"mp_user_id_present":        s.mpClient.UserID != "" && !strings.Contains(s.mpClient.UserID, "coloque_seu"),
		"mp_webhook_url_configured": s.mpClient.WebhookURL != "",
	})
}

func (s *Server) handleListNumbers(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"tickets": s.raffleStore.ListAll(),
	})
}

func (s *Server) handleCreatePixPayment(c *gin.Context) {
	var req ChooseNumberPixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.raffleStore.CheckAvailable(req.Number); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	// Valor fixo por cota: R$ 1,00
	amount := 1.00
	description := fmt.Sprintf("Sorteio Samuel - Bilhete #%d", req.Number)

	extRef := raffle.FormatExternalReference(req.Number)
	payResp, rawBody, status, err := s.mpClient.CreatePixPayment(
		c.Request.Context(),
		amount,
		req.Email,
		extRef,
		description,
	)
	if err != nil {
		if len(rawBody) > 0 {
			c.Data(status, "application/json", rawBody)
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	txID := fmt.Sprintf("%d", payResp.ID)
	txData := payResp.PointOfInteraction.TransactionData
	ticket, err := s.raffleStore.ReservePending(raffle.Ticket{
		Number:            req.Number,
		BuyerEmail:        req.Email,
		BuyerWhatsApp:     req.WhatsApp,
		Amount:            amount,
		APIType:           "payments",
		TransactionID:     txID,
		ExternalReference: extRef,
		QRCode:            txData.QRCode,
		QRCodeBase64:      txData.QRCodeBase64,
		TicketURL:         txData.TicketURL,
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(status, gin.H{
		"message":         "Número reservado! Realize o pagamento via PIX para confirmar.",
		"ticket":          ticket,
		"mp_payment_data": payResp,
	})
}

func (s *Server) handleGetPaymentStatus(c *gin.Context) {
	paymentID := c.Param("id")
	payResp, rawBody, status, err := s.mpClient.GetPayment(c.Request.Context(), paymentID)
	if err != nil {
		if len(rawBody) > 0 {
			c.Data(status, "application/json", rawBody)
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	var updatedTicket *raffle.Ticket
	if payResp.IsPaid() {
		txID := fmt.Sprintf("%d", payResp.ID)
		updatedTicket, _ = s.raffleStore.MarkAsPaid(txID, payResp.ExternalReference)
	}

	c.JSON(http.StatusOK, gin.H{
		"is_paid":         payResp.IsPaid(),
		"ticket":          updatedTicket,
		"mp_payment_data": payResp,
	})
}

func (s *Server) handleWebhook(c *gin.Context) {
	var notif mercadopago.WebhookNotification
	_ = c.ShouldBindJSON(&notif)

	// Suporte tanto para body JSON quanto para query params (?data.id=...&type=...)
	resourceID := notif.Data.ID
	if resourceID == "" {
		resourceID = c.Query("data.id")
	}
	if resourceID == "" {
		resourceID = c.Query("id")
	}

	eventType := notif.Type
	if eventType == "" {
		eventType = notif.Topic
	}
	if eventType == "" {
		eventType = c.Query("type")
	}
	if eventType == "" {
		eventType = c.Query("topic")
	}
	if eventType == "" {
		if strings.HasPrefix(notif.Action, "order.") || strings.HasPrefix(resourceID, "ORD") {
			eventType = "order"
		} else {
			eventType = "payment"
		}
	}

	if resourceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing data.id in webhook notification"})
		return
	}

	log.Printf("[Webhook MercadoPago] Recebido type=%s action=%s id=%s", eventType, notif.Action, resourceID)

	if eventType == "order" || strings.HasPrefix(resourceID, "ORD") {
		orderResp, _, status, err := s.mpClient.GetOrder(c.Request.Context(), resourceID)
		if err != nil {
			log.Printf("[Webhook MercadoPago] Aviso ao consultar order %s: %v (status %d)", resourceID, err, status)
			// Sempre responder 200 OK para o Mercado Pago em testes/simulações para evitar retries infinitos
			c.JSON(http.StatusOK, gin.H{
				"status": "received",
				"notice": fmt.Sprintf("order %s not found in MP API: %v", resourceID, err),
			})
			return
		}

		if orderResp.IsPaid() {
			ticket, found := s.raffleStore.MarkAsPaid(orderResp.ID, orderResp.ExternalReference)
			c.JSON(http.StatusOK, gin.H{
				"status":       "confirmed",
				"type":         "order",
				"number_found": found,
				"ticket":       ticket,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":    "received_not_paid_yet",
			"type":      "order",
			"mp_status": orderResp.Status,
		})
		return
	}

	// Default: Payment notification (/v1/payments/{id})
	payResp, _, status, err := s.mpClient.GetPayment(c.Request.Context(), resourceID)
	if err != nil {
		log.Printf("[Webhook MercadoPago] Aviso ao consultar payment %s: %v (status %d)", resourceID, err, status)
		// Sempre responder 200 OK para o Mercado Pago (especialmente no botão de "Testar" do painel que envia id fictício 123456)
		c.JSON(http.StatusOK, gin.H{
			"status": "received",
			"notice": fmt.Sprintf("payment %s not found in MP API: %v", resourceID, err),
		})
		return
	}

	if payResp.IsPaid() {
		txID := fmt.Sprintf("%d", payResp.ID)
		ticket, found := s.raffleStore.MarkAsPaid(txID, payResp.ExternalReference)
		c.JSON(http.StatusOK, gin.H{
			"status":       "confirmed",
			"type":         "payment",
			"number_found": found,
			"ticket":       ticket,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "received_not_paid_yet",
		"type":      "payment",
		"mp_status": payResp.Status,
	})
}

func (s *Server) handleCreateStore(c *gin.Context) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	var storeReq mercadopago.CreateStoreRequest
	if len(strings.TrimSpace(string(bodyBytes))) == 0 {
		storeReq = mercadopago.DefaultTestStoreRequest()
	} else {
		if err := json.Unmarshal(bodyBytes, &storeReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid store JSON: " + err.Error()})
			return
		}
	}

	respBytes, status, err := s.mpClient.CreateStore(c.Request.Context(), storeReq)
	if err != nil {
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.Data(status, "application/json", respBytes)
}

func (s *Server) handleCreatePOS(c *gin.Context) {
	var posReq mercadopago.CreatePOSRequest
	if err := c.ShouldBindJSON(&posReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid POS JSON: " + err.Error()})
		return
	}

	if posReq.Name == "" {
		posReq.Name = "POS-001"
	}
	if posReq.Config == nil {
		posReq.Config = &mercadopago.POSConfig{
			QR: mercadopago.POSQRConfig{
				OperatingMode: "pdv",
			},
		}
	}

	respBytes, status, err := s.mpClient.CreatePOS(c.Request.Context(), posReq)
	if err != nil {
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.Data(status, "application/json", respBytes)
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Aviso: arquivo .env não encontrado, utilizando variáveis de ambiente do sistema.")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	accessToken := os.Getenv("MP_ACCESS_TOKEN")
	userID := os.Getenv("MP_USER_ID")
	webhookURL := os.Getenv("MP_WEBHOOK_URL")

	mpClient := mercadopago.NewClient(accessToken, userID, webhookURL)
	raffleStore := raffle.NewStore()
	srv := NewServer(mpClient, raffleStore)

	router := srv.SetupRouter()
	log.Printf("Servidor Sorteio Online iniciado na porta :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Erro ao iniciar servidor Gin: %v", err)
	}
}
