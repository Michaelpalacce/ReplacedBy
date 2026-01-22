package handlers

import "github.com/Michaelpalacce/ReplacedByAI/internal/services"

type EntryHandler struct {
	Service *services.EntryService
}

func NewEntryHandler(service *services.EntryService) *EntryHandler {
	return &EntryHandler{
		Service: service,
	}
}
