package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"satuara_be/domain/contracts"
	"satuara_be/domain/dto"
	"satuara_be/domain/entity"
	"satuara_be/domain/enums"
	"satuara_be/domain/errx"
	"satuara_be/pkg/crypto"
)

type chatService struct {
	conversationRepo contracts.ConversationRepository
	messageRepo      contracts.MessageRepository
	counselorRepo    contracts.CounselorRepository
	directory        contracts.CounselorDirectory // data konselor di daftar percakapan
	tx               contracts.Transactor
	cipher           *crypto.Cipher // isi pesan selalu terenkripsi
	now              func() time.Time
}

// NewChatService membuat service chat. Dependency dioper dari server (dependency injection).
func NewChatService(
	conversationRepo contracts.ConversationRepository,
	messageRepo contracts.MessageRepository,
	counselorRepo contracts.CounselorRepository,
	directory contracts.CounselorDirectory,
	tx contracts.Transactor,
	cipher *crypto.Cipher,
	now func() time.Time,
) contracts.ChatService {
	return &chatService{conversationRepo: conversationRepo, messageRepo: messageRepo, counselorRepo: counselorRepo,
		directory: directory, tx: tx, cipher: cipher, now: now}
}

// GetConversations: pelapor melihat miliknya; konselor melihat yang ditujukan kepadanya.
func (s *chatService) GetConversations(ctx context.Context, a dto.Actor) ([]dto.Conversation, error) {
	var (
		convs []entity.Conversation
		err   error
	)
	switch {
	case a.IsStudent():
		convs, err = s.conversationRepo.FindByStudent(ctx, a.UserID)
	case a.IsCounselor():
		convs, err = s.conversationRepo.FindByCounselor(ctx, a.CounselorID)
	default:
		return []dto.Conversation{}, nil
	}
	if err != nil {
		return nil, err
	}
	return s.conversations(ctx, a, convs)
}

// StartListening: advisory lock per mahasiswa mencegah dua klik bersamaan membuat dua ruang.
func (s *chatService) StartListening(ctx context.Context, a dto.Actor) (*dto.Conversation, error) {
	var conv *entity.Conversation
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if err := s.conversationRepo.LockStudent(ctx, a.UserID); err != nil {
			return err
		}
		existing, err := s.conversationRepo.FindListening(ctx, a.UserID)
		if err == nil {
			conv = existing
			return nil
		}
		if !errors.Is(err, errx.ErrNotFound) {
			return err
		}

		listener, err := s.pickListener(ctx)
		if err != nil {
			return err
		}
		now := s.now()
		conv = entity.NewListeningConversation(a.UserID, listener.ID, now)
		if err := s.conversationRepo.Create(ctx, conv); err != nil {
			return err
		}
		return s.post(ctx, conv.ID, enums.SenderKonselor, "Halo, aku "+listener.FirstName()+" dari ULTKSP. "+
			"Di sini kamu tidak perlu membuat laporan. Kamu boleh bercerita sedikit demi sedikit.", now)
	})
	if err != nil {
		return nil, err
	}
	res, err := s.conversations(ctx, a, []entity.Conversation{*conv})
	if err != nil {
		return nil, err
	}
	return &res[0], nil
}

// pickListener memilih konselor ULTKSP aktif yang paling sedikit menangani percakapan "tanpa_laporan".
func (s *chatService) pickListener(ctx context.Context) (*entity.Counselor, error) {
	list, err := s.counselorRepo.FindActive(ctx, enums.ULTKSPFacultyID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errx.ErrNoListener
	}
	ids := make([]string, 0, len(list))
	for _, c := range list {
		ids = append(ids, c.ID)
	}
	load, err := s.conversationRepo.CountListening(ctx, ids)
	if err != nil {
		return nil, err
	}
	pick := &list[0]
	for i := range list[1:] {
		if c := &list[i+1]; load[c.ID] < load[pick.ID] {
			pick = c
		}
	}
	return pick, nil
}

func (s *chatService) GetMessages(ctx context.Context, a dto.Actor, conversationID string, after *time.Time) ([]dto.ChatMessage, error) {
	if _, err := s.participantOf(ctx, a, conversationID); err != nil {
		return nil, err
	}
	msgs, err := s.messageRepo.FindByConversation(ctx, conversationID, after)
	if err != nil {
		return nil, err
	}
	res := make([]dto.ChatMessage, 0, len(msgs))
	for i := range msgs {
		body, err := s.cipher.DecryptString(msgs[i].BodyEnc)
		if err != nil {
			return nil, fmt.Errorf("decrypt message: %w", err)
		}
		res = append(res, dto.NewChatMessage(&msgs[i], body))
	}
	return res, nil
}

// SendMessage: isi pesan sudah dirapikan & divalidasi handler (dto.SendMessageRequest.Validate).
func (s *chatService) SendMessage(ctx context.Context, a dto.Actor, conversationID string, req dto.SendMessageRequest) (*dto.ChatMessage, error) {
	if _, err := s.participantOf(ctx, a, conversationID); err != nil {
		return nil, err
	}
	sender := enums.SenderPelapor
	if a.IsCounselor() {
		sender = enums.SenderKonselor
	}
	enc, err := s.cipher.EncryptString(req.Body)
	if err != nil {
		return nil, fmt.Errorf("encrypt message: %w", err)
	}
	m := entity.NewMessage(conversationID, sender, enc, s.now())
	if err := s.messageRepo.Create(ctx, m); err != nil {
		return nil, err
	}
	res := dto.NewChatMessage(m, req.Body)
	return &res, nil
}

func (s *chatService) MarkRead(ctx context.Context, a dto.Actor, conversationID string) error {
	if _, err := s.participantOf(ctx, a, conversationID); err != nil {
		return err
	}
	return s.messageRepo.MarkRead(ctx, conversationID, otherSender(a), s.now())
}

// participantOf memastikan pengguna berhak atas percakapan. Bukan miliknya → "tidak ditemukan".
func (s *chatService) participantOf(ctx context.Context, a dto.Actor, conversationID string) (*entity.Conversation, error) {
	conv, err := s.conversationRepo.FindByID(ctx, conversationID)
	if err != nil {
		return nil, err // errx.ErrConversationNotFound
	}
	if !conv.IsParticipant(a.Role, a.UserID, a.CounselorID) {
		return nil, errx.ErrConversationNotFound
	}
	return conv, nil
}

// post menyimpan pesan terenkripsi atas nama sender.
func (s *chatService) post(ctx context.Context, conversationID, sender, body string, at time.Time) error {
	enc, err := s.cipher.EncryptString(body)
	if err != nil {
		return fmt.Errorf("encrypt message: %w", err)
	}
	return s.messageRepo.Create(ctx, entity.NewMessage(conversationID, sender, enc, at))
}

// conversations membentuk dto.Conversation (pesan terakhir, jumlah belum dibaca, konselor), urut pesan
// terakhir terbaru; percakapan tanpa pesan di akhir.
func (s *chatService) conversations(ctx context.Context, a dto.Actor, convs []entity.Conversation) ([]dto.Conversation, error) {
	ids := make([]string, 0, len(convs))
	counselorIDs := make([]string, 0, len(convs))
	for _, c := range convs {
		ids = append(ids, c.ID)
		counselorIDs = append(counselorIDs, c.CounselorID)
	}
	latest, err := s.messageRepo.FindLatest(ctx, ids)
	if err != nil {
		return nil, err
	}
	unread, err := s.messageRepo.CountUnread(ctx, ids, otherSender(a))
	if err != nil {
		return nil, err
	}
	counselors, err := s.directory.SummariesByID(ctx, counselorIDs)
	if err != nil {
		return nil, err
	}

	res := make([]dto.Conversation, 0, len(convs))
	for _, c := range convs {
		item := dto.Conversation{ID: c.ID, Kind: c.Kind, CaseCode: c.CaseCode, Counselor: counselors[c.CounselorID],
			Unread: unread[c.ID]}
		if m, ok := latest[c.ID]; ok {
			body, err := s.cipher.DecryptString(m.BodyEnc)
			if err != nil {
				return nil, fmt.Errorf("decrypt message: %w", err)
			}
			item.LastMessage = &dto.LastMessage{Body: body, Sender: m.Sender, SentAt: m.SentAt}
		}
		res = append(res, item)
	}
	slices.SortStableFunc(res, func(x, y dto.Conversation) int {
		switch {
		case x.LastMessage == nil && y.LastMessage == nil:
			return 0
		case x.LastMessage == nil:
			return 1
		case y.LastMessage == nil:
			return -1
		}
		return y.LastMessage.SentAt.Compare(x.LastMessage.SentAt)
	})
	return res, nil
}

// otherSender: pesan "dari pihak lain" untuk pengguna ini (dipakai unread & tandai dibaca).
func otherSender(a dto.Actor) string {
	if a.IsCounselor() {
		return enums.SenderPelapor
	}
	return enums.SenderKonselor
}
