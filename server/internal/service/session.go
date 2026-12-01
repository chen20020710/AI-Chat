package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
)

type SessionService struct {
	sessions *repository.SessionRepository
	messages *repository.MessageRepository
	agents   *repository.AgentRepository
}

func NewSessionService(
	sessions *repository.SessionRepository,
	messages *repository.MessageRepository,
	agents *repository.AgentRepository,
) *SessionService {
	return &SessionService{sessions: sessions, messages: messages, agents: agents}
}

func (s *SessionService) List(ctx context.Context, userID, keyword, agentID string, page, pageSize int) ([]model.Session, int64, error) {
	page, pageSize = normalizePage(page, pageSize, 50)
	keyword = strings.TrimSpace(keyword)
	sessions, total, err := s.sessions.List(ctx, userID, keyword, strings.TrimSpace(agentID), page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	if err = s.fillAgentNames(ctx, sessions); err != nil {
		return nil, 0, err
	}
	return sessions, total, nil
}

func (s *SessionService) Create(ctx context.Context, userID, agentID, title string) (*model.Session, error) {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return nil, fmt.Errorf("%w: agentId 不能为空", ErrInvalidParameter)
	}
	agent, err := s.agents.GetByID(ctx, agentID)
	if err != nil {
		return nil, repositoryError(err)
	}
	if !agent.Enabled {
		return nil, fmt.Errorf("%w: 智能体已停用", ErrForbidden)
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = "新对话"
	}
	if utf8.RuneCountInString(title) > 255 {
		return nil, fmt.Errorf("%w: 会话标题过长", ErrInvalidParameter)
	}
	session := &model.Session{Title: title, AgentID: agentID, AgentName: agent.Name, UserID: userID}
	if err = s.sessions.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *SessionService) UpdateTitle(ctx context.Context, userID, id, title string) (*model.Session, error) {
	title = strings.TrimSpace(title)
	if id == "" || title == "" || utf8.RuneCountInString(title) > 255 {
		return nil, fmt.Errorf("%w: 会话 ID 和 1-255 字标题为必填项", ErrInvalidParameter)
	}
	if err := s.sessions.UpdateTitle(ctx, id, userID, title); err != nil {
		return nil, repositoryError(err)
	}
	session, err := s.sessions.GetByIDForUser(ctx, id, userID)
	if err != nil {
		return nil, repositoryError(err)
	}
	agent, err := s.agents.GetByID(ctx, session.AgentID)
	if err == nil {
		session.AgentName = agent.Name
	}
	return session, nil
}

func (s *SessionService) Delete(ctx context.Context, userID, id string) error {
	if id == "" {
		return fmt.Errorf("%w: 会话 ID 不能为空", ErrInvalidParameter)
	}
	return repositoryError(s.sessions.DeleteWithMessages(ctx, id, userID))
}

func (s *SessionService) Messages(ctx context.Context, userID, sessionID string) ([]model.Message, error) {
	if _, err := s.sessions.GetByIDForUser(ctx, sessionID, userID); err != nil {
		return nil, repositoryError(err)
	}
	return s.messages.ListBySession(ctx, sessionID)
}

func (s *SessionService) fillAgentNames(ctx context.Context, sessions []model.Session) error {
	if len(sessions) == 0 {
		return nil
	}
	idSet := make(map[string]struct{})
	ids := make([]string, 0)
	for i := range sessions {
		if _, ok := idSet[sessions[i].AgentID]; !ok {
			idSet[sessions[i].AgentID] = struct{}{}
			ids = append(ids, sessions[i].AgentID)
		}
	}
	agents, err := s.agents.GetByIDs(ctx, ids)
	if err != nil {
		return err
	}
	names := make(map[string]string, len(agents))
	for i := range agents {
		names[agents[i].ID] = agents[i].Name
	}
	for i := range sessions {
		sessions[i].AgentName = names[sessions[i].AgentID]
	}
	return nil
}

func normalizePage(page, pageSize, defaultSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = defaultSize
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
