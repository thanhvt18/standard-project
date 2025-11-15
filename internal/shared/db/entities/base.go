package entities

type (
	Entity interface {
		GetIdField() string
	}

	BaseEntity struct {
	}
)

func (e BaseEntity) GetIdField() string {
	return "id"
}
