package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"sorteio_samuel/internal/database"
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
	mpClient   *mercadopago.Client
	raffleRepo raffle.Repository
}

func NewServer(mpClient *mercadopago.Client, raffleRepo raffle.Repository) *Server {
	return &Server{
		mpClient:   mpClient,
		raffleRepo: raffleRepo,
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
	r.GET("/api/landing", s.handleGetLanding)
	r.GET("/api/raffles", s.handleListRaffles)
	r.GET("/api/raffles/:id", s.handleGetRaffle)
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

func (s *Server) handleGetLanding(c *gin.Context) {
	blocks, err := s.raffleRepo.ListLandingBlocks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"blocks": blocks,
	})
}

func (s *Server) handleListRaffles(c *gin.Context) {
	raffles, err := s.raffleRepo.ListPublicRaffles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	active := make([]raffle.Raffle, 0)
	finished := make([]raffle.Raffle, 0)
	for _, rf := range raffles {
		if rf.Status == raffle.RaffleStatusActive {
			active = append(active, rf)
		} else {
			finished = append(finished, rf)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"active":   active,
		"finished": finished,
		"all":      raffles,
	})
}

func (s *Server) handleGetRaffle(c *gin.Context) {
	id := c.Param("id")
	rf, err := s.raffleRepo.GetRaffleByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if rf == nil || rf.Status == raffle.RaffleStatusDraft {
		c.JSON(http.StatusNotFound, gin.H{"error": "sorteio não encontrado"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"raffle": rf,
	})
}

func (s *Server) handleListNumbers(c *gin.Context) {
	tickets, err := s.raffleRepo.ListTickets(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"tickets": tickets,
	})
}

func (s *Server) handleCreatePixPayment(c *gin.Context) {
	var req ChooseNumberPixRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Reserva transacional no banco com TTL de 3 minutos
	ttl := 3 * time.Minute
	amount := 1.00 // Cota fixa R$ 1,00

	reservation, err := s.raffleRepo.CheckAndReserve(c.Request.Context(), req.Number, req.Email, req.WhatsApp, amount, ttl)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	description := fmt.Sprintf("Sorteio Samuel - Bilhete #%d", req.Number)
	payResp, rawBody, status, err := s.mpClient.CreatePixPayment(
		c.Request.Context(),
		amount,
		req.Email,
		reservation.ExternalReference,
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

	// Atualiza os dados de pagamento (QR code) na reserva
	_ = s.raffleRepo.SavePaymentInfo(
		c.Request.Context(),
		reservation.ID,
		txID,
		txData.QRCode,
		txData.QRCodeBase64,
		txData.TicketURL,
	)

	reservation.TransactionID = txID
	reservation.QRCode = txData.QRCode
	reservation.QRCodeBase64 = txData.QRCodeBase64
	reservation.TicketURL = txData.TicketURL

	c.JSON(status, gin.H{
		"message":         "Número reservado por 3 minutos! Realize o pagamento via PIX para confirmar.",
		"ticket":          reservation,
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

	var updatedRes *raffle.Reservation
	if payResp.IsPaid() {
		txID := fmt.Sprintf("%d", payResp.ID)
		updatedRes, _ = s.raffleRepo.ConfirmPayment(c.Request.Context(), txID, payResp.ExternalReference)
	}

	c.JSON(http.StatusOK, gin.H{
		"is_paid":         payResp.IsPaid(),
		"ticket":          updatedRes,
		"mp_payment_data": payResp,
	})
}

func (s *Server) handleWebhook(c *gin.Context) {
	var notif mercadopago.WebhookNotification
	_ = c.ShouldBindJSON(&notif)

	resourceID := notif.Data.ID
	if resourceID == "" {
		resourceID = c.Query("data.id")
	}
	if resourceID == "" {
		resourceID = c.Query("id")
	}

	if resourceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing data.id in webhook notification"})
		return
	}

	eventType := notif.Type
	if eventType == "" {
		eventType = notif.Topic
	}
	if eventType == "" {
		eventType = c.Query("type")
	}
	if eventType == "" {
		eventType = "payment"
	}

	log.Printf("[Webhook MercadoPago] Recebido type=%s action=%s id=%s", eventType, notif.Action, resourceID)

	payResp, _, status, err := s.mpClient.GetPayment(c.Request.Context(), resourceID)
	if err != nil {
		log.Printf("[Webhook MercadoPago] Aviso ao consultar payment %s: %v (status %d)", resourceID, err, status)
		c.JSON(http.StatusOK, gin.H{
			"status": "received",
			"notice": fmt.Sprintf("payment %s not found in MP API: %v", resourceID, err),
		})
		return
	}

	if payResp.IsPaid() {
		txID := fmt.Sprintf("%d", payResp.ID)
		reservation, err := s.raffleRepo.ConfirmPayment(c.Request.Context(), txID, payResp.ExternalReference)
		c.JSON(http.StatusOK, gin.H{
			"status":       "confirmed",
			"type":         "payment",
			"confirmed":    err == nil,
			"reservation":  reservation,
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

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/sorteio.db"
	}

	repo, err := database.NewSQLiteRepository(dbPath)
	if err != nil {
		log.Fatalf("Erro ao inicializar banco de dados SQLite: %v", err)
	}
	defer repo.Close()

	// Background worker para expirar reservas após 3 minutos
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if count, err := repo.ExpireOldReservations(context.Background()); err == nil && count > 0 {
				log.Printf("[Worker TTL] %d reservas expiradas foram liberadas para novos compradores.", count)
			}
		}
	}()

	accessToken := os.Getenv("MP_ACCESS_TOKEN")
	userID := os.Getenv("MP_USER_ID")
	webhookURL := os.Getenv("MP_WEBHOOK_URL")

	mpClient := mercadopago.NewClient(accessToken, userID, webhookURL)
	srv := NewServer(mpClient, repo)

	router := srv.SetupRouter()
	log.Printf("Servidor Sorteio Online iniciado na porta :%s (Banco: %s)", port, dbPath)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Erro ao iniciar servidor Gin: %v", err)
	}
}
