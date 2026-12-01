package service

import (
	"errors"

	"gorm.io/gorm"
)

var (
	ErrInvalidParameter = errors.New("invalid parameter")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrNotFound         = errors.New("resource not found")
	ErrConflict         = errors.New("resource conflict")
	ErrDuplicate        = errors.New("duplicate")
	ErrRateLimited      = errors.New("rate limit exceeded")
	ErrExternal          = errors.New("upstream service error")
	ErrEmptyModelResponse = errors.New("模型未返回有效内容，请重试")
)

func repositoryError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}
