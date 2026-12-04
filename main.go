package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sorteio_samuel/internal/auth"
	"sorteio_samuel/internal/database"
	"sorteio_samuel/internal/mercadopago"
	"sorteio_samuel/internal/raffle"
	"sorteio_samuel/internal/whatsapp"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

const (
	defaultJWTSecret  = "dev-sorteio-samuel-jwt-secret-change-in-prod"
	defaultHMACSecret = "dev-sorteio-samuel-hmac-secret-change-in-prod"
	jwtTokenTTL       = 7 * 24 * time.Hour
	maxUploadSize     = 15 << 20 // 15 MB
)

type ChooseNumberPixRequest struct {
	Number int `json:"number" binding:"required,gt=0"`
}

type CreateOrderRequest struct {
	Numbers  []int `json:"numbers"`
	Quantity int   `json:"quantity"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=2"`
	CPF      string `json:"cpf" binding:"required"`
	WhatsApp string `json:"whatsapp" binding:"required,min=8"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"` // E-mail ou CPF
	Password   string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	Name     string `json:"name" binding:"required,min=2"`
	Email    string `json:"email" binding:"required,email"`
	WhatsApp string `json:"whatsapp" binding:"required,min=8"`
}

type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

type AdminRaffleRequest struct {
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	CoverImageURL string     `json:"cover_image_url"`
	TicketPrice   float64    `json:"ticket_price"`
	RangeMode     string     `json:"range_mode"`
	RangeStart    int        `json:"range_start"`
	RangeEnd      *int       `json:"range_end"`
	Status        string     `json:"status"`
	StartsAt      *time.Time `json:"starts_at"`
	EndsAt        *time.Time `json:"ends_at"`
	MetadataJSON  string     `json:"metadata_json"`
}

type AdminPhysicalSaleRequest struct {
	Buyer    raffle.PhysicalBuyerInput `json:"buyer"`
	Numbers  []int                     `json:"numbers"`
	Quantity int                       `json:"quantity"`
}

type AdminDrawRequest struct {
	Method         string `json:"method" binding:"required"` // "system_random" | "physical_external"
	ExternalNumber *int   `json:"external_number"`
	Notes          string `json:"notes"`
}

type AdminUpdateUserRequest struct {
	Name        string `json:"name" binding:"required,min=2"`
	CPF         string `json:"cpf" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	WhatsApp    string `json:"whatsapp" binding:"required,min=8"`
	Role        string `json:"role"`
	NewPassword string `json:"new_password"`
}

type AdminLandingBlockRequest struct {
	Type         string `json:"type"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	DisplayOrder int    `json:"display_order"`
	Active       *bool  `json:"active"`
}

type AdminReorderLandingRequest struct {
	IDs []string `json:"ids" binding:"required,min=1"`
}

type AdminWhatsAppTestRequest struct {
	Phone   string `json:"phone" binding:"required"`
	Message string `json:"message" binding:"required"`
}

type Server struct {
	mpClient   *mercadopago.Client
	raffleRepo raffle.Repository
	waService  whatsapp.Service
	jwtSecret  string
	hmacSecret string
	uploadsDir string
}

func NewServer(mpClient *mercadopago.Client, raffleRepo raffle.Repository, secrets ...string) *Server {
	jwtSec := defaultJWTSecret
	if len(secrets) > 0 && strings.TrimSpace(secrets[0]) != "" {
		jwtSec = strings.TrimSpace(secrets[0])
	}
	hmacSec := strings.TrimSpace(os.Getenv("RECEIPT_HMAC_SECRET"))
	if len(secrets) > 1 && strings.TrimSpace(secrets[1]) != "" {
		hmacSec = strings.TrimSpace(secrets[1])
	}
	if hmacSec == "" {
		hmacSec = defaultHMACSecret
	}
	uploadsDir := strings.TrimSpace(os.Getenv("UPLOADS_DIR"))
	if uploadsDir == "" {
		uploadsDir = "./data/uploads"
	}
	return &Server{
		mpClient:   mpClient,
		raffleRepo: raffleRepo,
		jwtSecret:  jwtSec,
		hmacSecret: hmacSec,
		uploadsDir: uploadsDir,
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

	// Arquivos estáticos enviados pelo admin (imagens/vídeos)
	_ = os.MkdirAll(s.uploadsDir, 0755)
	r.Static("/uploads", s.uploadsDir)

	// Rotas públicas
	r.GET("/health", s.handleHealth)
	r.GET("/api/landing", s.handleGetLanding)
	r.GET("/api/raffles", s.handleListRaffles)
	r.GET("/api/raffles/:id", s.handleGetRaffle)
	r.GET("/api/raffles/:id/tickets", s.handleListRaffleTickets)
	r.GET("/api/numbers", s.handleListNumbers)

	// Autenticação (E-mail ou CPF + Senha)
	r.POST("/api/auth/register", s.handleRegister)
	r.POST("/api/auth/login", s.handleLogin)

	// Rotas autenticadas (Participante ou Admin)
	authGroup := r.Group("/api", auth.AuthRequired(s.jwtSecret))
	{
		authGroup.GET("/me", s.handleGetMe)
		authGroup.PUT("/me", s.handleUpdateMe)
		authGroup.PUT("/me/password", s.handleUpdatePassword)
		authGroup.POST("/payments/pix", s.handleCreatePixPayment)
		authGroup.POST("/raffles/:id/orders", s.handleCreateRaffleOrder)
		authGroup.GET("/orders/:id/status", s.handleGetOrderStatus)
	}

	// Rotas exclusivas de Administrador (RBAC)
	adminGroup := r.Group("/api/admin", auth.AuthRequired(s.jwtSecret), auth.AdminOnly())
	{
		adminGroup.GET("/dashboard", s.handleAdminDashboard)
		adminGroup.GET("/raffles", s.handleAdminListRaffles)
		adminGroup.POST("/raffles", s.handleAdminCreateRaffle)
		adminGroup.PUT("/raffles/:id", s.handleAdminUpdateRaffle)
		adminGroup.DELETE("/raffles/:id", s.handleAdminDeleteRaffle)
		adminGroup.GET("/raffles/:id/participants", s.handleAdminRaffleParticipants)
		adminGroup.POST("/raffles/:id/physical-sale", s.handleAdminPhysicalSale)
		adminGroup.POST("/raffles/:id/close", s.handleAdminCloseRaffle)
		adminGroup.POST("/raffles/:id/draw", s.handleAdminDrawRaffle)
		adminGroup.GET("/users", s.handleAdminListUsers)
		adminGroup.PUT("/users/:id", s.handleAdminUpdateUser)
		adminGroup.POST("/uploads", s.handleAdminUploadMedia)
		adminGroup.GET("/landing", s.handleAdminListLandingBlocks)
		adminGroup.POST("/landing", s.handleAdminCreateLandingBlock)
		adminGroup.PUT("/landing/reorder", s.handleAdminReorderLandingBlocks)
		adminGroup.PUT("/landing/:id", s.handleAdminUpdateLandingBlock)
		adminGroup.DELETE("/landing/:id", s.handleAdminDeleteLandingBlock)
		adminGroup.GET("/whatsapp/status", s.handleAdminWhatsAppStatus)
		adminGroup.POST("/whatsapp/connect", s.handleAdminWhatsAppConnect)
		adminGroup.POST("/whatsapp/disconnect", s.handleAdminWhatsAppDisconnect)
		adminGroup.POST("/whatsapp/resend/:receiptId", s.handleAdminWhatsAppResendReceipt)
		adminGroup.POST("/whatsapp/test", s.handleAdminWhatsAppTest)
		adminGroup.GET("/receipts/validate/:hash", s.handleAdminValidateReceipt)
	}

	// Consulta de status do pagamento (usada pelo polling após criação)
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

func (s *Server) handleRegister(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos: verifique nome, CPF, WhatsApp, e-mail e senha (mín. 6 caracteres)"})
		return
	}

	if !auth.ValidateCPF(req.CPF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CPF inválido"})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar senha"})
		return
	}

	user, err := s.raffleRepo.CreateUser(c.Request.Context(), raffle.User{
		Name:         req.Name,
		CPF:          req.CPF,
		Email:        req.Email,
		WhatsApp:     req.WhatsApp,
		PasswordHash: hash,
		Role:         raffle.UserRoleUser,
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	token, err := auth.GenerateToken(s.jwtSecret, user.ID, string(user.Role), jwtTokenTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token de sessão"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "informe e-mail ou CPF e senha"})
		return
	}

	user, err := s.raffleRepo.GetUserByEmailOrCPF(c.Request.Context(), req.Identifier)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao buscar conta"})
		return
	}
	if user == nil || !auth.CheckPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "e-mail/CPF ou senha inválidos"})
		return
	}

	token, err := auth.GenerateToken(s.jwtSecret, user.ID, string(user.Role), jwtTokenTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao gerar token de sessão"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleGetMe(c *gin.Context) {
	userID := c.GetString(auth.ContextUserIDKey)
	user, err := s.raffleRepo.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário não encontrado"})
		return
	}

	tickets, err := s.raffleRepo.ListReservationsByEmail(c.Request.Context(), user.Email)
	if err != nil {
		tickets = []raffle.Reservation{}
	}

	userReceipts, err := s.raffleRepo.ListReceiptsByUser(c.Request.Context(), user.ID)
	if err != nil {
		userReceipts = []raffle.Receipt{}
	}

	c.JSON(http.StatusOK, gin.H{
		"user":     user,
		"tickets":  tickets,
		"receipts": userReceipts,
	})
}

func (s *Server) handleUpdateMe(c *gin.Context) {
	userID := c.GetString(auth.ContextUserIDKey)
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos para atualização de perfil"})
		return
	}

	updated, err := s.raffleRepo.UpdateUserProfile(c.Request.Context(), userID, req.Name, req.Email, req.WhatsApp)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Perfil atualizado com sucesso",
		"user":    updated,
	})
}

func (s *Server) handleUpdatePassword(c *gin.Context) {
	userID := c.GetString(auth.ContextUserIDKey)
	var req UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "informe a senha atual e a nova senha (mín. 6 caracteres)"})
		return
	}

	user, err := s.raffleRepo.GetUserByID(c.Request.Context(), userID)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário não encontrado"})
		return
	}

	if !auth.CheckPassword(user.PasswordHash, req.CurrentPassword) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "senha atual incorreta"})
		return
	}

	newHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar nova senha"})
		return
	}

	if err := s.raffleRepo.UpdateUserPassword(c.Request.Context(), userID, newHash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao atualizar senha"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Senha alterada com sucesso",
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

func (s *Server) handleListRaffleTickets(c *gin.Context) {
	raffleID := c.Param("id")
	rf, err := s.raffleRepo.GetRaffleByID(c.Request.Context(), raffleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if rf == nil || rf.Status == raffle.RaffleStatusDraft {
		c.JSON(http.StatusNotFound, gin.H{"error": "sorteio não encontrado"})
		return
	}

	tickets, err := s.raffleRepo.ListRaffleTickets(c.Request.Context(), raffleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalPaid := 0
	totalPending := 0
	for _, t := range tickets {
		if t.Status == raffle.StatusPaid {
			totalPaid++
		} else if t.Status == raffle.StatusPending {
			totalPending++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"tickets":       tickets,
		"total_paid":    totalPaid,
		"total_pending": totalPending,
	})
}

func (s *Server) handleCreateRaffleOrder(c *gin.Context) {
	raffleID := c.Param("id")
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados do pedido inválidos"})
		return
	}

	userID := c.GetString(auth.ContextUserIDKey)
	user, err := s.raffleRepo.GetUserByID(c.Request.Context(), userID)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário autenticado não encontrado"})
		return
	}

	rf, err := s.raffleRepo.GetRaffleByID(c.Request.Context(), raffleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if rf == nil || rf.Status == raffle.RaffleStatusDraft {
		c.JSON(http.StatusNotFound, gin.H{"error": "sorteio não encontrado"})
		return
	}

	ttl := 3 * time.Minute
	var details *raffle.OrderDetails
	if rf.RangeMode == raffle.RangeModeFixed {
		details, err = s.raffleRepo.CreateFixedOrderTx(c.Request.Context(), raffleID, user.ID, req.Numbers, ttl)
	} else {
		details, err = s.raffleRepo.CreateUnlimitedOrderTx(c.Request.Context(), raffleID, user.ID, req.Quantity, ttl)
	}
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrRaffleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrNumbersUnavailable), errors.Is(err, raffle.ErrRaffleNotActive):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrInvalidOrderInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	extRef := raffle.FormatOrderExternalReference(details.Order.ID)
	description := fmt.Sprintf("%s — %d cota(s)", rf.Title, details.Order.Quantity)

	payResp, rawBody, status, err := s.mpClient.CreatePixPayment(
		c.Request.Context(),
		details.Order.TotalAmount,
		user.Email,
		extRef,
		description,
	)
	if err != nil {
		if cancelErr := s.raffleRepo.CancelOrder(c.Request.Context(), details.Order.ID); cancelErr != nil {
			log.Printf("[Order][Cancel] falha ao liberar cotas do pedido %s após erro do Mercado Pago: %v", details.Order.ID, cancelErr)
		}
		writeMercadoPagoError(c, "CreateRaffleOrder", extRef, user.Email, status, rawBody, err)
		return
	}

	txID := fmt.Sprintf("%d", payResp.ID)
	txData := payResp.PointOfInteraction.TransactionData

	_ = s.raffleRepo.SaveOrderPaymentInfo(
		c.Request.Context(),
		details.Order.ID,
		txID,
		txData.QRCode,
		txData.QRCodeBase64,
		txData.TicketURL,
	)

	details.Order.MPPaymentID = txID
	details.Order.QRCode = txData.QRCode
	details.Order.QRCodeBase64 = txData.QRCodeBase64
	details.Order.TicketURL = txData.TicketURL

	c.JSON(http.StatusCreated, gin.H{
		"message":         "Cotas reservadas por 3 minutos! Realize o pagamento via PIX para confirmar e emitir seus comprovantes.",
		"order":           details.Order,
		"tickets":         details.Tickets,
		"mp_payment_data": payResp,
	})
}

func (s *Server) handleGetOrderStatus(c *gin.Context) {
	orderID := c.Param("id")
	userID := c.GetString(auth.ContextUserIDKey)
	userRole := c.GetString(auth.ContextUserRoleKey)

	details, err := s.raffleRepo.GetOrderDetails(c.Request.Context(), orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if details == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pedido não encontrado"})
		return
	}
	if details.Order.UserID != userID && userRole != string(raffle.UserRoleAdmin) {
		c.JSON(http.StatusForbidden, gin.H{"error": "acesso negado a este pedido"})
		return
	}

	// Se ainda está pendente e possui mp_payment_id, consulta a API do Mercado Pago para confirmação ativa
	if details.Order.Status == raffle.OrderStatusPending && details.Order.MPPaymentID != "" {
		payResp, _, _, err := s.mpClient.GetPayment(c.Request.Context(), details.Order.MPPaymentID)
		if err == nil && payResp != nil && payResp.IsPaid() {
			txID := fmt.Sprintf("%d", payResp.ID)
			if confirmed, confErr := s.raffleRepo.ConfirmOrderPayment(c.Request.Context(), txID, payResp.ExternalReference, s.hmacSecret); confErr == nil && confirmed != nil {
				details = confirmed
				s.dispatchReceiptsAsync(confirmed.Receipts)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"is_paid":  details.Order.Status == raffle.OrderStatusPaid,
		"order":    details.Order,
		"tickets":  details.Tickets,
		"receipts": details.Receipts,
	})
}

func (s *Server) handleAdminValidateReceipt(c *gin.Context) {
	hash := c.Param("hash")
	result, err := s.raffleRepo.ValidateReceiptByHash(c.Request.Context(), hash, s.hmacSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleAdminDashboard(c *gin.Context) {
	dash, err := s.raffleRepo.GetAdminDashboard(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dash)
}

func (s *Server) handleAdminListRaffles(c *gin.Context) {
	raffles, err := s.raffleRepo.ListAllRaffles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"raffles": raffles})
}

func (s *Server) handleAdminCreateRaffle(c *gin.Context) {
	var req AdminRaffleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados do sorteio inválidos"})
		return
	}
	created, err := s.raffleRepo.CreateRaffle(c.Request.Context(), raffle.Raffle{
		Title:         req.Title,
		Description:   req.Description,
		CoverImageURL: req.CoverImageURL,
		TicketPrice:   req.TicketPrice,
		RangeMode:     raffle.RangeMode(req.RangeMode),
		RangeStart:    req.RangeStart,
		RangeEnd:      req.RangeEnd,
		Status:        raffle.RaffleStatus(req.Status),
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		MetadataJSON:  req.MetadataJSON,
	})
	if err != nil {
		if errors.Is(err, raffle.ErrInvalidOrderInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"raffle": created})
}

func (s *Server) handleAdminUpdateRaffle(c *gin.Context) {
	id := c.Param("id")
	var req AdminRaffleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados do sorteio inválidos"})
		return
	}
	updated, err := s.raffleRepo.UpdateRaffle(c.Request.Context(), raffle.Raffle{
		ID:            id,
		Title:         req.Title,
		Description:   req.Description,
		CoverImageURL: req.CoverImageURL,
		TicketPrice:   req.TicketPrice,
		RangeStart:    req.RangeStart,
		RangeEnd:      req.RangeEnd,
		Status:        raffle.RaffleStatus(req.Status),
		StartsAt:      req.StartsAt,
		EndsAt:        req.EndsAt,
		MetadataJSON:  req.MetadataJSON,
	})
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrRaffleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrInvalidOrderInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"raffle": updated})
}

func (s *Server) handleAdminDeleteRaffle(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do sorteio é obrigatório"})
		return
	}

	if err := s.raffleRepo.DeleteRaffle(c.Request.Context(), id); err != nil {
		if errors.Is(err, raffle.ErrRaffleNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sorteio excluído com sucesso.",
		"id":      id,
	})
}

func (s *Server) handleAdminRaffleParticipants(c *gin.Context) {
	id := c.Param("id")
	rf, err := s.raffleRepo.GetRaffleByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if rf == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sorteio não encontrado"})
		return
	}

	participants, err := s.raffleRepo.ListRaffleParticipants(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"raffle":       rf,
		"participants": participants,
	})
}

func (s *Server) handleAdminPhysicalSale(c *gin.Context) {
	id := c.Param("id")
	var req AdminPhysicalSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados da venda física inválidos"})
		return
	}

	details, err := s.raffleRepo.CreatePhysicalSaleTx(
		c.Request.Context(),
		id,
		req.Buyer,
		req.Numbers,
		req.Quantity,
		s.hmacSecret,
	)
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrRaffleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrNumbersUnavailable), errors.Is(err, raffle.ErrRaffleNotActive):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrInvalidOrderInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	s.dispatchReceiptsAsync(details.Receipts)

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Venda física registrada e comprovantes oficiais emitidos!",
		"order":    details.Order,
		"tickets":  details.Tickets,
		"receipts": details.Receipts,
	})
}

func (s *Server) handleAdminCloseRaffle(c *gin.Context) {
	id := c.Param("id")
	rf, err := s.raffleRepo.CloseRaffle(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrRaffleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrRaffleAlreadyDrawn):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"raffle": rf})
}

func (s *Server) handleAdminDrawRaffle(c *gin.Context) {
	id := c.Param("id")
	var req AdminDrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "informe o método de apuração (system_random ou physical_external)"})
		return
	}

	result, err := s.raffleRepo.DrawRaffleWinner(c.Request.Context(), id, req.Method, req.ExternalNumber, req.Notes)
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrRaffleNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrRaffleAlreadyDrawn), errors.Is(err, raffle.ErrNoPaidTickets), errors.Is(err, raffle.ErrTicketNotPaid):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrInvalidOrderInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, result)
}

func (s *Server) handleAdminListUsers(c *gin.Context) {
	search := c.Query("q")
	users, err := s.raffleRepo.ListUsers(c.Request.Context(), search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (s *Server) handleAdminUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados inválidos: verifique nome, CPF, WhatsApp e e-mail"})
		return
	}

	if !auth.ValidateCPF(req.CPF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CPF inválido"})
		return
	}

	var passwordHash string
	if strings.TrimSpace(req.NewPassword) != "" {
		if len(req.NewPassword) < 6 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "a nova senha deve ter no mínimo 6 caracteres"})
			return
		}
		h, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao processar nova senha"})
			return
		}
		passwordHash = h
	}

	updated, err := s.raffleRepo.AdminUpdateUser(c.Request.Context(), id, raffle.AdminUserUpdateInput{
		Name:         req.Name,
		CPF:          req.CPF,
		Email:        req.Email,
		WhatsApp:     req.WhatsApp,
		Role:         raffle.UserRole(strings.TrimSpace(req.Role)),
		PasswordHash: passwordHash,
	})
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrInvalidOrderInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrLastAdminProtected):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Usuário atualizado com sucesso",
		"user":    updated,
	})
}

func (s *Server) handleAdminUploadMedia(c *gin.Context) {
	// Limite estrito de 15 MB no corpo da requisição (margem extra pequena para cabeçalhos multipart)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize+1<<20)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "arquivo excede o limite máximo de 15 MB"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "nenhum arquivo enviado no campo 'file'"})
		return
	}
	defer file.Close()

	if header.Size > maxUploadSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "arquivo excede o limite máximo de 15 MB"})
		return
	}

	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "erro ao ler arquivo enviado"})
		return
	}
	if int64(len(data)) > maxUploadSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "arquivo excede o limite máximo de 15 MB"})
		return
	}

	detectedMIME := http.DetectContentType(data)
	origExt := strings.ToLower(filepath.Ext(header.Filename))

	mediaType := ""
	ext := ""
	switch {
	case detectedMIME == "image/jpeg":
		mediaType, ext = "image", ".jpg"
	case detectedMIME == "image/png":
		mediaType, ext = "image", ".png"
	case detectedMIME == "image/webp":
		mediaType, ext = "image", ".webp"
	case detectedMIME == "image/gif":
		mediaType, ext = "image", ".gif"
	case detectedMIME == "video/mp4" || origExt == ".mp4":
		mediaType, ext = "video", ".mp4"
	case detectedMIME == "video/webm" || origExt == ".webm":
		mediaType, ext = "video", ".webm"
	case detectedMIME == "video/quicktime" || origExt == ".mov":
		mediaType, ext = "video", ".mov"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "formato não suportado: envie apenas imagens (JPG, PNG, WEBP, GIF) ou vídeos (MP4, WEBM, MOV)"})
		return
	}

	if err := os.MkdirAll(s.uploadsDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao preparar diretório de uploads"})
		return
	}

	filename := uuid.NewString() + ext
	destPath := filepath.Join(s.uploadsDir, filename)
	if err := os.WriteFile(destPath, data, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao salvar arquivo enviado"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"url":      "/uploads/" + filename,
		"type":     mediaType,
		"filename": filename,
		"size":     len(data),
	})
}

func (s *Server) handleAdminListLandingBlocks(c *gin.Context) {
	blocks, err := s.raffleRepo.ListAllLandingBlocks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"blocks": blocks})
}

func (s *Server) handleAdminCreateLandingBlock(c *gin.Context) {
	var req AdminLandingBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados do bloco inválidos"})
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	created, err := s.raffleRepo.CreateLandingBlock(c.Request.Context(), raffle.LandingBlock{
		Type:         req.Type,
		Title:        req.Title,
		Content:      req.Content,
		DisplayOrder: req.DisplayOrder,
		Active:       active,
	})
	if err != nil {
		if errors.Is(err, raffle.ErrInvalidOrderInput) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"block": created})
}

func (s *Server) handleAdminUpdateLandingBlock(c *gin.Context) {
	id := c.Param("id")
	var req AdminLandingBlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados do bloco inválidos"})
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	updated, err := s.raffleRepo.UpdateLandingBlock(c.Request.Context(), raffle.LandingBlock{
		ID:           id,
		Type:         req.Type,
		Title:        req.Title,
		Content:      req.Content,
		DisplayOrder: req.DisplayOrder,
		Active:       active,
	})
	if err != nil {
		switch {
		case errors.Is(err, raffle.ErrLandingBlockNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, raffle.ErrInvalidOrderInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"block": updated})
}

func (s *Server) handleAdminDeleteLandingBlock(c *gin.Context) {
	id := c.Param("id")
	if err := s.raffleRepo.DeleteLandingBlock(c.Request.Context(), id); err != nil {
		if errors.Is(err, raffle.ErrLandingBlockNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Bloco removido com sucesso"})
}

func (s *Server) handleAdminReorderLandingBlocks(c *gin.Context) {
	var req AdminReorderLandingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "informe a ordem dos blocos"})
		return
	}
	if err := s.raffleRepo.ReorderLandingBlocks(c.Request.Context(), req.IDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	blocks, _ := s.raffleRepo.ListAllLandingBlocks(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"blocks": blocks})
}

func (s *Server) dispatchReceiptsAsync(receiptList []raffle.Receipt) {
	if s.waService == nil || len(receiptList) == 0 {
		return
	}
	if !s.waService.Status().Connected {
		return
	}

	pending := make([]raffle.Receipt, 0, len(receiptList))
	for _, rc := range receiptList {
		if rc.WhatsAppStatus == "" || rc.WhatsAppStatus == "not_sent" {
			pending = append(pending, rc)
		}
	}
	if len(pending) == 0 {
		return
	}

	go func(items []raffle.Receipt) {
		for idx, rc := range items {
			if idx > 0 {
				time.Sleep(600 * time.Millisecond)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			err := s.waService.SendReceipt(ctx, rc)
			cancel()

			if err != nil {
				log.Printf("[WhatsApp] Falha ao enviar comprovante #%d (%s): %v", rc.Number, rc.ID, err)
				_ = s.raffleRepo.UpdateReceiptWhatsAppStatus(context.Background(), rc.ID, "failed")
			} else {
				log.Printf("[WhatsApp] Comprovante #%d enviado para %s", rc.Number, rc.BuyerWhatsApp)
				_ = s.raffleRepo.UpdateReceiptWhatsAppStatus(context.Background(), rc.ID, "sent")
			}
		}
	}(pending)
}

func (s *Server) handleAdminWhatsAppStatus(c *gin.Context) {
	var status whatsapp.StatusInfo
	if s.waService != nil {
		status = s.waService.Status()
	} else {
		status = whatsapp.StatusInfo{Status: "disconnected", Connected: false, UpdatedAt: time.Now().UTC()}
	}
	recent, err := s.raffleRepo.ListRecentReceipts(c.Request.Context(), 50)
	if err != nil {
		recent = []raffle.Receipt{}
	}
	c.JSON(http.StatusOK, gin.H{
		"whatsapp": status,
		"receipts": recent,
	})
}

func (s *Server) handleAdminWhatsAppConnect(c *gin.Context) {
	if s.waService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "serviço de WhatsApp não inicializado"})
		return
	}
	if err := s.waService.Connect(c.Request.Context()); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "erro ao iniciar conexão do WhatsApp: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "Conexão iniciada",
		"whatsapp": s.waService.Status(),
	})
}

func (s *Server) handleAdminWhatsAppDisconnect(c *gin.Context) {
	if s.waService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "serviço de WhatsApp não inicializado"})
		return
	}
	if err := s.waService.Disconnect(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":  "WhatsApp desconectado com sucesso",
		"whatsapp": s.waService.Status(),
	})
}

func (s *Server) handleAdminWhatsAppResendReceipt(c *gin.Context) {
	if s.waService == nil || !s.waService.Status().Connected {
		c.JSON(http.StatusConflict, gin.H{"error": "conecte o WhatsApp primeiro para reenviar comprovantes"})
		return
	}

	receiptID := c.Param("receiptId")
	rc, err := s.raffleRepo.GetReceiptByID(c.Request.Context(), receiptID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if rc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "comprovante não encontrado"})
		return
	}

	if err := s.waService.SendReceipt(c.Request.Context(), *rc); err != nil {
		_ = s.raffleRepo.UpdateReceiptWhatsAppStatus(c.Request.Context(), rc.ID, "failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "falha ao enviar comprovante: " + err.Error()})
		return
	}

	_ = s.raffleRepo.UpdateReceiptWhatsAppStatus(c.Request.Context(), rc.ID, "sent")
	rc.WhatsAppStatus = "sent"
	c.JSON(http.StatusOK, gin.H{
		"message": "Comprovante reenviado via WhatsApp com sucesso!",
		"receipt": rc,
	})
}

func (s *Server) handleAdminWhatsAppTest(c *gin.Context) {
	if s.waService == nil || !s.waService.Status().Connected {
		c.JSON(http.StatusConflict, gin.H{"error": "conecte o WhatsApp primeiro para enviar mensagem de teste"})
		return
	}
	var req AdminWhatsAppTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "informe o número de WhatsApp e a mensagem"})
		return
	}
	if err := s.waService.SendText(c.Request.Context(), req.Phone, req.Message); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "falha ao enviar mensagem: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Mensagem de teste enviada com sucesso!"})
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

	userID := c.GetString(auth.ContextUserIDKey)
	user, err := s.raffleRepo.GetUserByID(c.Request.Context(), userID)
	if err != nil || user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "usuário autenticado não encontrado"})
		return
	}

	// Reserva transacional no banco com TTL de 3 minutos usando os dados do usuário logado
	ttl := 3 * time.Minute
	amount := 1.00 // Cota fixa R$ 1,00

	reservation, err := s.raffleRepo.CheckAndReserve(c.Request.Context(), req.Number, user.Email, user.WhatsApp, amount, ttl)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	description := fmt.Sprintf("Sorteio Samuel - Bilhete #%d", req.Number)
	payResp, rawBody, status, err := s.mpClient.CreatePixPayment(
		c.Request.Context(),
		amount,
		user.Email,
		reservation.ExternalReference,
		description,
	)
	if err != nil {
		if cancelErr := s.raffleRepo.CancelReservation(c.Request.Context(), reservation.ID); cancelErr != nil {
			log.Printf("[Reservation][Cancel] falha ao liberar reserva %s após erro do Mercado Pago: %v", reservation.ID, cancelErr)
		}
		writeMercadoPagoError(c, "CreatePixPayment", reservation.ExternalReference, user.Email, status, rawBody, err)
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
		writeMercadoPagoError(c, "GetPayment", paymentID, "", status, rawBody, err)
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
		if _, isOrder := raffle.ParseOrderExternalReference(payResp.ExternalReference); isOrder {
			details, err := s.raffleRepo.ConfirmOrderPayment(c.Request.Context(), txID, payResp.ExternalReference, s.hmacSecret)
			if err == nil && details != nil {
				s.dispatchReceiptsAsync(details.Receipts)
			}
			c.JSON(http.StatusOK, gin.H{
				"status":        "confirmed",
				"type":          "order",
				"confirmed":     err == nil,
				"order_details": details,
			})
			return
		}
		reservation, err := s.raffleRepo.ConfirmPayment(c.Request.Context(), txID, payResp.ExternalReference)
		c.JSON(http.StatusOK, gin.H{
			"status":      "confirmed",
			"type":        "payment",
			"confirmed":   err == nil,
			"reservation": reservation,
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

func seedAdminIfConfigured(ctx context.Context, repo raffle.Repository) {
	email := strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))
	cpf := strings.TrimSpace(os.Getenv("ADMIN_CPF"))
	password := os.Getenv("ADMIN_PASSWORD")
	if email == "" || cpf == "" || password == "" {
		return
	}

	count, err := repo.CountAdmins(ctx)
	if err != nil || count > 0 {
		return
	}

	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	if name == "" {
		name = "Administrador"
	}
	whatsapp := strings.TrimSpace(os.Getenv("ADMIN_WHATSAPP"))
	if whatsapp == "" {
		whatsapp = "00000000000"
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Printf("[Seed Admin] Erro ao gerar hash da senha: %v", err)
		return
	}

	if _, err := repo.CreateUser(ctx, raffle.User{
		Name:         name,
		CPF:          cpf,
		Email:        email,
		WhatsApp:     whatsapp,
		PasswordHash: hash,
		Role:         raffle.UserRoleAdmin,
	}); err != nil {
		log.Printf("[Seed Admin] Aviso ao criar admin inicial: %v", err)
		return
	}
	log.Printf("[Seed Admin] Conta administradora inicial criada (%s)", email)
}

func writeMercadoPagoError(c *gin.Context, op, ref, payerEmail string, status int, rawBody []byte, err error) {
	log.Printf("[MercadoPago][%s] erro ref=%s payer=%s status=%d err=%v body=%s", op, ref, payerEmail, status, err, strings.TrimSpace(string(rawBody)))

	userMsg, parsed := mercadopago.FormatAPIErrorMessage(status, rawBody, err)
	respStatus := status
	if respStatus < 400 || respStatus > 599 {
		respStatus = http.StatusBadGateway
	}

	payload := gin.H{
		"error":     userMsg,
		"mp_status": status,
	}
	if parsed != nil {
		if parsed.Error != "" {
			payload["mp_error"] = parsed.Error
		}
		if parsed.Message != "" {
			payload["mp_message"] = parsed.Message
		}
		if len(parsed.Cause) > 0 {
			payload["mp_causes"] = parsed.Cause
		}
	}
	c.JSON(respStatus, payload)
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

	seedAdminIfConfigured(context.Background(), repo)

	// Background worker para expirar reservas e pedidos após 3 minutos
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if count, err := repo.ExpireOldReservations(context.Background()); err == nil && count > 0 {
				log.Printf("[Worker TTL] %d reservas legadas expiradas foram liberadas.", count)
			}
			if count, err := repo.ExpireOldOrders(context.Background()); err == nil && count > 0 {
				log.Printf("[Worker TTL] %d pedidos multi-números expirados foram liberados.", count)
			}
		}
	}()

	accessToken := os.Getenv("MP_ACCESS_TOKEN")
	userID := os.Getenv("MP_USER_ID")
	webhookURL := os.Getenv("MP_WEBHOOK_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	hmacSecret := os.Getenv("RECEIPT_HMAC_SECRET")

	mpClient := mercadopago.NewClient(accessToken, userID, webhookURL)
	srv := NewServer(mpClient, repo, jwtSecret, hmacSecret)

	waDBPath := strings.TrimSpace(os.Getenv("WHATSAPP_DB_PATH"))
	if waDBPath == "" {
		waDBPath = "./data/whatsapp.db"
	}
	if waSvc, err := whatsapp.NewWhatsMeowService(waDBPath); err != nil {
		log.Printf("[WhatsApp] Aviso ao inicializar serviço whatsmeow: %v", err)
	} else {
		srv.waService = waSvc
		defer waSvc.Close()
	}

	router := srv.SetupRouter()
	log.Printf("Servidor Sorteio Online iniciado na porta :%s (Banco: %s)", port, dbPath)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Erro ao iniciar servidor Gin: %v", err)
	}
}
