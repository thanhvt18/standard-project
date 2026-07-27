package repo

import (
	"comx.com/golang-base-project/internal/shared/db/entities"
)

type (
	AccountRepository struct {
		BaseRepository[entities.Account, int64]
	}
)
