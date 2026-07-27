package gvalidator

import (
	"fmt"
	"log"
	"net/mail"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"comx.com/golang-base-project/library/gvalidator/vi"
	"github.com/iancoleman/strcase"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"

	validator "github.com/go-playground/validator/v10"
)

type GValidator struct {
	*validator.Validate
}

var (
	trans ut.Translator
	uni   *ut.UniversalTranslator
	once  sync.Once
)

// New return instance of validate
func NewValidator() *GValidator {

	valid := &GValidator{}
	once.Do(func() {
		// get translator
		en := en.New()
		uni = ut.New(en, en)

		trans, _ = uni.GetTranslator("en")
		valid.Validate = validator.New()
		err := vi.RegisterDefaultTranslations(valid.Validate, trans)
		if err != nil {
			log.Printf("error when register default translation: %+v\n", err)
		}
	})

	valid.Validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := fld.Tag.Get("field_name")
		if name == "-" {
			return ""
		} else if name == "" {
			return strcase.ToSnake(fld.Name)
		}
		return name
	})

	valid.Validate.RegisterValidation("code", validateCommonCode)
	valid.Validate.RegisterValidation("api", validateUrlApi)
	valid.Validate.RegisterValidation("phone", validatePhone)
	valid.Validate.RegisterValidation("custom_email", validateCustomEmail)
	valid.Validate.RegisterValidation("date_format", validateDateFormat)

	return valid
}

func (v *GValidator) ValidateStruct(s interface{}) error {
	err := v.Validate.Struct(s)
	if err == nil {
		return nil
	}

	data := err.(validator.ValidationErrors)
	e := data[0]
	transMsg := translate(e)
	transMsg = strings.Replace(transMsg, e.Field()+" ", "", 1)

	fullPathFieldName := e.Namespace()
	pathFieldName := removeTopStruct(fullPathFieldName)
	return fmt.Errorf(transMsg, pathFieldName)
}

func (v *GValidator) Engine() any {
	return v.Validate
}

func removeTopStruct(fieldName string) string {
	return fieldName[strings.Index(fieldName, ".")+1:]
}

func (v *GValidator) Variable(in interface{}, rule string) error {
	err := v.Validate.Var(in, rule)
	if err == nil {
		return nil
	}

	e := err.(validator.ValidationErrors)[0]
	transMsg := translate(e)
	transMsg = strings.Replace(transMsg, e.Field()+" ", "", 1)

	fullPathFieldName := e.Namespace()
	pathFieldName := removeTopStruct(fullPathFieldName)
	return fmt.Errorf(transMsg, pathFieldName)
}

func translate(err validator.FieldError) string {
	return err.Translate(trans)
}

func validateCommonCode(fl validator.FieldLevel) bool {
	matched, _ := regexp.Match("^[a-zA-Z0-9_-]*$", []byte(fl.Field().String()))
	return matched
}

func validateUrlApi(fl validator.FieldLevel) bool {
	matched, _ := regexp.Match(`https?:\/\/(www\.)?[-a-zA-Z0-9@:%._\+~#=]{2,256}\.[a-z]{2,6}\b([-a-zA-Z0-9@:%_\+.~#?&//=]*)`, []byte(fl.Field().String()))
	return matched
}

func validatePhone(fl validator.FieldLevel) bool {
	matched, _ := regexp.Match(`^(0[3|5|7|8|9])+([0-9]{8})\b`, []byte(fl.Field().String()))
	return matched
}

func validateCustomEmail(fl validator.FieldLevel) bool {
	_, err := mail.ParseAddress(fl.Field().String())
	return err == nil
}

func validateDateFormat(fl validator.FieldLevel) bool {
	// Register layout for date format here
	mapLayout := map[string]string{
		"yyMMddHHmm": "0601021504",
	}
	dateFormat := fl.Param()
	layout, ok := mapLayout[dateFormat]
	if !ok {
		return false
	}
	_, err := time.Parse(layout, fl.Field().String())
	return err == nil
}
