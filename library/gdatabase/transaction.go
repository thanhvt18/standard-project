package gdatabase

import "gorm.io/gorm"

func RunInTx(fn func() error) error {
	return GetDatabase().Transaction(func(tx *gorm.DB) error {
		return fn()
	})
}
