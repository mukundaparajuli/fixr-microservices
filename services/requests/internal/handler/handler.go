package handler

type RequestsHandler struct {
	profileHandler *ProfileHandler
	requestHandler *RequestHandler
}

func NewRequestsHandler() *RequestsHandler {
	return &RequestsHandler{
		profileHandler: NewProfileHandler(),
		requestHandler: NewRequestHandler(),
	}
}
