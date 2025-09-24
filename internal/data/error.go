package data

import (
	"errors"

	"gorm.io/gorm"

	"example.com/pkg/go-kit/errorx"
)

func Err(err error) error {
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrDuplicatedKey):
			return errorx.WithCode(errorx.ErrDBDuplicatedKey, err.Error(), "")
		case errors.Is(err, gorm.ErrRecordNotFound):
			return errorx.WithCode(errorx.ErrPageNotFound, err.Error(), "")
		default:
			return errorx.WithCode(errorx.ErrDatabase, err.Error(), "")
		}
	}

	return err
}
