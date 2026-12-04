package whatsapp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"sorteio_samuel/internal/raffle"

	qrcode "github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

type WhatsMeowService struct {
	container *sqlstore.Container
	client    *whatsmeow.Client
	mu        sync.RWMutex
	state     StatusInfo
}

// NewWhatsMeowService inicializa o cliente whatsmeow persistindo a sessão em SQLite puro Go (CGO_ENABLED=0).
func NewWhatsMeowService(dbPath string) (*WhatsMeowService, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create whatsapp db directory: %w", err)
		}
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", dbPath)
	ctx := context.Background()
	dbLog := waLog.Stdout("WA-DB", "WARN", true)

	container, err := sqlstore.New(ctx, "sqlite", dsn, dbLog)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize whatsmeow sqlstore: %w", err)
	}

	svc := &WhatsMeowService{
		container: container,
		state: StatusInfo{
			Status:    "disconnected",
			Connected: false,
			UpdatedAt: time.Now().UTC(),
		},
	}
	if err := svc.initClientFromDevice(ctx); err != nil {
		return nil, fmt.Errorf("failed to create whatsmeow client: %w", err)
	}

	// Se já existir uma sessão pareada anteriormente, reconecta automaticamente em background
	if svc.client.Store != nil && svc.client.Store.ID != nil {
		go func() {
			if err := svc.Connect(context.Background()); err != nil {
				log.Printf("[WhatsApp] Aviso ao reconectar sessão salva: %v", err)
			}
		}()
	}

	return svc, nil
}

func (s *WhatsMeowService) initClientFromDevice(ctx context.Context) error {
	deviceStore, err := s.container.GetFirstDevice(ctx)
	if err != nil {
		return err
	}
	clientLog := waLog.Stdout("WA-Client", "WARN", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)
	client.AddEventHandler(s.handleEvent)
	s.client = client
	return nil
}

func (s *WhatsMeowService) handleEvent(evt interface{}) {
	switch evt.(type) {
	case *events.Connected:
		s.mu.Lock()
		phone := ""
		if s.client != nil && s.client.Store != nil && s.client.Store.ID != nil {
			phone = s.client.Store.ID.User
		}
		s.state = StatusInfo{
			Status:    "connected",
			Connected: true,
			Phone:     phone,
			UpdatedAt: time.Now().UTC(),
		}
		s.mu.Unlock()
		log.Printf("[WhatsApp] Conectado com sucesso (%s)", phone)

	case *events.Disconnected:
		s.mu.Lock()
		if s.state.Status != "qr_pending" {
			s.state.Status = "disconnected"
			s.state.Connected = false
			s.state.UpdatedAt = time.Now().UTC()
		}
		s.mu.Unlock()

	case *events.LoggedOut:
		s.mu.Lock()
		s.state = StatusInfo{
			Status:    "disconnected",
			Connected: false,
			LastError: "Sessão desconectada no celular. Escaneie o QR Code novamente.",
			UpdatedAt: time.Now().UTC(),
		}
		s.mu.Unlock()
	}
}

func (s *WhatsMeowService) Status() StatusInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	info := s.state
	if s.client != nil && s.client.IsConnected() && s.client.IsLoggedIn() {
		info.Connected = true
		info.Status = "connected"
		if s.client.Store != nil && s.client.Store.ID != nil {
			info.Phone = s.client.Store.ID.User
		}
		info.QRCode = ""
		info.QRCodeBase64 = ""
	}
	return info
}

func (s *WhatsMeowService) Connect(ctx context.Context) error {
	s.mu.Lock()
	if s.client == nil {
		if err := s.initClientFromDevice(context.Background()); err != nil {
			s.mu.Unlock()
			return err
		}
	}
	if s.client.IsConnected() && s.client.IsLoggedIn() {
		s.state.Status = "connected"
		s.state.Connected = true
		s.state.UpdatedAt = time.Now().UTC()
		s.mu.Unlock()
		return nil
	}
	if s.state.Status == "qr_pending" || s.state.Status == "connecting" {
		s.mu.Unlock()
		return nil
	}

	s.state.Status = "connecting"
	s.state.LastError = ""
	s.state.UpdatedAt = time.Now().UTC()
	client := s.client
	s.mu.Unlock()

	// Caso já tenha sessão salva, conecta diretamente
	if client.Store.ID != nil {
		if err := client.Connect(); err != nil {
			s.mu.Lock()
			s.state.Status = "disconnected"
			s.state.Connected = false
			s.state.LastError = err.Error()
			s.state.UpdatedAt = time.Now().UTC()
			s.mu.Unlock()
			return err
		}
		return nil
	}

	// Sem sessão salva: abre canal de QR Code para pareamento
	qrChan, err := client.GetQRChannel(context.Background())
	if err != nil {
		s.mu.Lock()
		s.state.Status = "disconnected"
		s.state.LastError = err.Error()
		s.state.UpdatedAt = time.Now().UTC()
		s.mu.Unlock()
		return err
	}

	if err := client.Connect(); err != nil {
		s.mu.Lock()
		s.state.Status = "disconnected"
		s.state.LastError = err.Error()
		s.state.UpdatedAt = time.Now().UTC()
		s.mu.Unlock()
		return err
	}

	go func() {
		for evt := range qrChan {
			switch evt.Event {
			case "code":
				var b64 string
				if pngBytes, err := qrcode.Encode(evt.Code, qrcode.Medium, 280); err == nil {
					b64 = base64.StdEncoding.EncodeToString(pngBytes)
				}
				s.mu.Lock()
				s.state = StatusInfo{
					Status:       "qr_pending",
					Connected:    false,
					QRCode:       evt.Code,
					QRCodeBase64: b64,
					UpdatedAt:    time.Now().UTC(),
				}
				s.mu.Unlock()
			case "success":
				s.mu.Lock()
				phone := ""
				if client.Store != nil && client.Store.ID != nil {
					phone = client.Store.ID.User
				}
				s.state = StatusInfo{
					Status:    "connected",
					Connected: true,
					Phone:     phone,
					UpdatedAt: time.Now().UTC(),
				}
				s.mu.Unlock()
			case "timeout":
				client.Disconnect()
				s.mu.Lock()
				s.state = StatusInfo{
					Status:    "disconnected",
					Connected: false,
					LastError: "Tempo do QR Code esgotado. Clique em Conectar WhatsApp para gerar um novo código.",
					UpdatedAt: time.Now().UTC(),
				}
				s.mu.Unlock()
			}
		}
	}()

	return nil
}

func (s *WhatsMeowService) Disconnect(ctx context.Context) error {
	s.mu.Lock()
	client := s.client
	s.mu.Unlock()

	if client != nil {
		if client.IsLoggedIn() {
			_ = client.Logout(ctx)
		}
		client.Disconnect()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.initClientFromDevice(context.Background())
	s.state = StatusInfo{
		Status:    "disconnected",
		Connected: false,
		UpdatedAt: time.Now().UTC(),
	}
	return nil
}

func (s *WhatsMeowService) resolveJID(ctx context.Context, rawPhone string) (types.JID, error) {
	candidates := PhoneCandidatesBR(rawPhone)
	if len(candidates) == 0 {
		return types.EmptyJID, errors.New("número de WhatsApp inválido")
	}

	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()
	if client == nil || !client.IsConnected() || !client.IsLoggedIn() {
		return types.EmptyJID, errors.New("WhatsApp não está conectado")
	}

	if resp, err := client.IsOnWhatsApp(ctx, candidates); err == nil {
		for _, item := range resp {
			if item.IsIn && !item.JID.IsEmpty() {
				return item.JID, nil
			}
		}
	}

	// Fallback direto para o número normalizado
	norm := strings.TrimPrefix(candidates[0], "+")
	return types.NewJID(norm, types.DefaultUserServer), nil
}

func (s *WhatsMeowService) SendText(ctx context.Context, phone, message string) error {
	jid, err := s.resolveJID(ctx, phone)
	if err != nil {
		return err
	}

	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	_, err = client.SendMessage(ctx, jid, &waE2E.Message{
		Conversation: proto.String(message),
	})
	return err
}

func (s *WhatsMeowService) SendReceipt(ctx context.Context, rc raffle.Receipt) error {
	jid, err := s.resolveJID(ctx, rc.BuyerWhatsApp)
	if err != nil {
		return err
	}

	s.mu.RLock()
	client := s.client
	s.mu.RUnlock()

	caption := BuildReceiptCaption(rc)

	// Gera PNG do QR Code do código de autenticidade para enviar como imagem oficial no WhatsApp
	pngBytes, qrErr := qrcode.Encode(rc.AuthHash, qrcode.Medium, 320)
	if qrErr == nil && len(pngBytes) > 0 {
		uploaded, upErr := client.Upload(ctx, pngBytes, whatsmeow.MediaImage)
		if upErr == nil {
			imgMsg := &waE2E.ImageMessage{
				Caption:       proto.String(caption),
				Mimetype:      proto.String("image/png"),
				URL:           proto.String(uploaded.URL),
				DirectPath:    proto.String(uploaded.DirectPath),
				MediaKey:      uploaded.MediaKey,
				FileEncSHA256: uploaded.FileEncSHA256,
				FileSHA256:    uploaded.FileSHA256,
				FileLength:    proto.Uint64(uint64(len(pngBytes))),
			}
			_, err = client.SendMessage(ctx, jid, &waE2E.Message{ImageMessage: imgMsg})
			if err == nil {
				return nil
			}
		}
	}

	// Fallback para mensagem de texto formatada caso o upload de imagem falhe
	_, err = client.SendMessage(ctx, jid, &waE2E.Message{
		Conversation: proto.String(caption),
	})
	return err
}

func (s *WhatsMeowService) Close() {
	s.mu.Lock()
	client := s.client
	s.mu.Unlock()
	if client != nil {
		client.Disconnect()
	}
}
