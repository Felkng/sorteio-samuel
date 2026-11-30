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

	"sorteio_samuel/internal/auth"
	"sorteio_samuel/internal/database"
	"sorteio_samuel/internal/mercadopago"
	"sorteio_samuel/internal/raffle"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const defaultJWTSecret = "dev-sorteio-samuel-jwt-secret-change-in-prod"
const jwtTokenTTL = 7 * 24 * time.Hour

type ChooseNumberPixRequest struct {
	Number int `json:"number" binding:"required,gt=0"`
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

type Server struct {
	mpClient   *mercadopago.Client
	raffleRepo raffle.Repository
	jwtSecret  string
}

func NewServer(mpClient *mercadopago.Client, raffleRepo raffle.Repository, jwtSecret ...string) *Server {
	secret := defaultJWTSecret
	if len(jwtSecret) > 0 && strings.TrimSpace(jwtSecret[0]) != "" {
		secret = strings.TrimSpace(jwtSecret[0])
	}
	return &Server{
		mpClient:   mpClient,
		raffleRepo: raffleRepo,
		jwtSecret:  secret,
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

	// Rotas públicas
	r.GET("/health", s.handleHealth)
	r.GET("/api/landing", s.handleGetLanding)
	r.GET("/api/raffles", s.handleListRaffles)
	r.GET("/api/raffles/:id", s.handleGetRaffle)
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

	c.JSON(http.StatusOK, gin.H{
		"user":    user,
		"tickets": tickets,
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
	jwtSecret := os.Getenv("JWT_SECRET")

	mpClient := mercadopago.NewClient(accessToken, userID, webhookURL)
	srv := NewServer(mpClient, repo, jwtSecret)

	router := srv.SetupRouter()
	log.Printf("Servidor Sorteio Online iniciado na porta :%s (Banco: %s)", port, dbPath)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Erro ao iniciar servidor Gin: %v", err)
	}
}
