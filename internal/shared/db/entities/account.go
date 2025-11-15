package entities

type (
	Account struct {
		BaseEntity
		Id int64 `gorm:"column:id;primary_key"`
	}
)

func (Account) TableName() string {
	return "account"
}
