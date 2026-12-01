package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
)

type UserService struct {
	users *repository.UserRepository
}

func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) Profile(ctx context.Context, userID string) (*model.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, repositoryError(err)
	}
	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID, nickname, avatar string) (*model.User, error) {
	nickname = strings.TrimSpace(nickname)
	avatar = strings.TrimSpace(avatar)
	if nickname == "" || utf8.RuneCountInString(nickname) > 64 {
		return nil, fmt.Errorf("%w: 昵称长度须为 1-64 个字符", ErrInvalidParameter)
	}
	if len(avatar) > 512 {
		return nil, fmt.Errorf("%w: 头像地址过长", ErrInvalidParameter)
	}
	if err := s.users.UpdateProfile(ctx, userID, nickname, avatar); err != nil {
		return nil, err
	}
	return s.Profile(ctx, userID)
}
