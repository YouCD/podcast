package service

import (
	"context"
	"fmt"

	"podcast/internal/database/dao"
	"podcast/internal/database/models"
)

// ChatService 聊天业务服务（会话 + 消息）
type ChatService struct {
	sessionsDAO *dao.ChatSessionsDAO
	messagesDAO *dao.MessagesDAO
}

// NewChatService 创建聊天服务
func NewChatService(sessionsDAO *dao.ChatSessionsDAO, messagesDAO *dao.MessagesDAO) *ChatService {
	return &ChatService{sessionsDAO: sessionsDAO, messagesDAO: messagesDAO}
}

// GetSessionBySessionID 根据 sessionID 获取会话
func (s *ChatService) GetSessionBySessionID(ctx context.Context, sessionID string) (*models.ChatSession, error) {
	session, err := s.sessionsDAO.GetSessionBySessionID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取会话 %s 失败: %w", sessionID, err)
	}
	return session, nil
}

// GetSessionsByUserID 获取用户所有会话列表
func (s *ChatService) GetSessionsByUserID(ctx context.Context, userID int) ([]models.ChatSession, error) {
	sessions, err := s.sessionsDAO.GetSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户 %d 的会话列表失败: %w", userID, err)
	}
	return sessions, nil
}

// CreateSession 创建会话
func (s *ChatService) CreateSession(ctx context.Context, session *models.ChatSession) error {
	if err := s.sessionsDAO.CreateSession(ctx, session); err != nil {
		return fmt.Errorf("创建会话失败: %w", err)
	}
	return nil
}

// UpdateSession 更新会话
func (s *ChatService) UpdateSession(ctx context.Context, session *models.ChatSession) error {
	if err := s.sessionsDAO.UpdateSession(ctx, session); err != nil {
		return fmt.Errorf("更新会话失败: %w", err)
	}
	return nil
}

// UpdateSessionTitle 更新会话标题
func (s *ChatService) UpdateSessionTitle(ctx context.Context, sessionID, title string) error {
	if err := s.sessionsDAO.UpdateSessionTitle(ctx, sessionID, title); err != nil {
		return fmt.Errorf("更新会话 %s 标题失败: %w", sessionID, err)
	}
	return nil
}

// DeleteSession 删除会话（会级联删除消息）
func (s *ChatService) DeleteSession(ctx context.Context, id uint) error {
	if err := s.sessionsDAO.DeleteSession(ctx, id); err != nil {
		return fmt.Errorf("删除会话 %d 失败: %w", id, err)
	}
	return nil
}

// GetMessagesBySessionID 获取会话下所有消息
func (s *ChatService) GetMessagesBySessionID(sessionID string) ([]*models.Message, error) {
	messages, err := s.messagesDAO.GetMessagesBySessionID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("获取会话 %s 的消息失败: %w", sessionID, err)
	}
	return messages, nil
}

// CreateMessage 创建一条消息
func (s *ChatService) CreateMessage(message *models.Message) error {
	if err := s.messagesDAO.CreateMessage(message); err != nil {
		return fmt.Errorf("创建消息失败: %w", err)
	}
	return nil
}
