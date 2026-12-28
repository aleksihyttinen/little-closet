package demo

import (
	"little-closet/internal/ai"
	"little-closet/internal/clothing"

	"github.com/gin-gonic/gin"
)

// The demo is public, so its location is fixed (Tampere) to keep clients from
// forcing new paid model calls by changing coordinates.
const (
	demoLatitude  = 61.5
	demoLongitude = 23.8
)

type Handler struct {
	userID          string
	clothingHandler *clothing.Handler
	aiHandler       *ai.Handler
}

func NewHandler(
	userID string,
	clothingHandler *clothing.Handler,
	aiHandler *ai.Handler,
) *Handler {
	return &Handler{
		userID:          userID,
		clothingHandler: clothingHandler,
		aiHandler:       aiHandler,
	}
}

func (h *Handler) List(c *gin.Context) {
	h.clothingHandler.ListForUser(c, h.userID)
}

func (h *Handler) ListCategories(c *gin.Context) {
	h.clothingHandler.ListCategoriesForUser(c, h.userID)
}

func (h *Handler) ListSizes(c *gin.Context) {
	h.clothingHandler.ListSizesForUser(c, h.userID)
}

func (h *Handler) GenerateOutfit(c *gin.Context) {
	h.aiHandler.GenerateOutfitAtLocation(c, h.userID, demoLatitude, demoLongitude)
}
