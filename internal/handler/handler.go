package handler

type handler struct {
	secretKey string
}

func NewHandler(secretKey string) *handler {
	return &handler{
		secretKey: secretKey,
	}
}