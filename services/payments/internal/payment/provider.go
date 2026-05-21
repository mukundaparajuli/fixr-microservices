package payment

import (
	"os"

	"github.com/voidarchive/nepal-payment-go/core"
	"github.com/voidarchive/nepal-payment-go/providers/esewa"
	"github.com/voidarchive/nepal-payment-go/providers/khalti"
)

func NewKhaltiProvider() (core.Provider, error) {
	return khalti.New(khalti.Config{
		SecretKey:  os.Getenv("KHALTI_SECRET_KEY"),
		WebsiteURL: os.Getenv("APP_URL"),
		Sandbox:    os.Getenv("APP_ENV") != "production",
	})
}

func NewEsewaProvider() (core.Provider, error) {
	return esewa.New(esewa.Config{
		SecretKey:   os.Getenv("ESEWA_SECRET_KEY"),
		ProductCode: os.Getenv("ESEWA_PRODUCT_CODE"),
		Sandbox:     os.Getenv("APP_ENV") != "production",
	})
}
