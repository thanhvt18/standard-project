package repo

import (
	"comx.com/golang-base-project/internal/shared/db/entities"
	"gorm.io/gorm"
)

type (
	BaseRepository[entityType entities.Entity, idType any] struct {
		db *gorm.DB
	}
)

func (a BaseRepository[entityType, idType]) GetById(id idType) (*entityType, error) {
	var entity entityType
	cur := a.db.Where(entity.GetIdField()+" = ?", id).Take(&entity)
	return &entity, cur.Error
}

func (a BaseRepository[entityType, idType]) Create(entity *entityType) error {
	return a.db.Create(entity).Error
}

func (a BaseRepository[entityType, idType]) CreateInBatches(entity []*entityType) error {
	return a.db.CreateInBatches(entity, 50).Error
}

func (a BaseRepository[entityType, idType]) Save(entity *entityType) error {
	return a.db.Save(entity).Error
}
