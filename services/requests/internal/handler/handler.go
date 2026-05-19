package handler

import "github.com/mukundaparajuli/fixr/requests/internal/service"

type RequestsHandler struct {
	ProfileHandler *ProfileHandler
	RequestHandler *RequestHandler
}

func NewRequestsHandler(requestsService *service.RequestsService) *RequestsHandler {
	return &RequestsHandler{
		ProfileHandler: NewProfileHandler(requestsService),
		RequestHandler: NewRequestHandler(requestsService),
	}
}
