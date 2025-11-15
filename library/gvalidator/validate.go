package gvalidator

type Validator interface {
	ValidateStruct(v interface{}) error
	Variable(in interface{}, rule string) error
	Engine() any
}

var (
	instance Validator
)

func GetInstance() Validator {
	if instance == nil {
		instance = NewValidator()
	}
	return instance
}

func Struct(v interface{}) error {
	return GetInstance().ValidateStruct(v)
}

func Variable(v interface{}, rule string) error {
	return GetInstance().Variable(v, rule)
}
