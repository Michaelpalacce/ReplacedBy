package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Michaelpalacce/ReplacedByAI/internal/models"
	"github.com/Michaelpalacce/ReplacedByAI/internal/services"
	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	Service *services.PostService
	log     *slog.Logger
}

func NewPostHandler(service *services.PostService, log *slog.Logger) *PostHandler {
	return &PostHandler{
		Service: service,
		log:     log.With("handler", "post"),
	}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	var post models.Post

	if err := c.ShouldBindJSON(&post); err != nil {
		h.log.Error("failed to decode request body", "err", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := h.Service.ValidatePost(&post); err != nil {
		h.log.Warn("post validation failed", "err", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdPost, err := h.Service.CreatePost(&post)
	if err != nil {
		h.log.Error("failed to create post", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create post"})
		return
	}

	h.log.Info("post created successfully", "id", createdPost.ID)
	c.JSON(http.StatusCreated, createdPost)
}

func (h *PostHandler) GetApprovedPosts(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid page number"})
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit number"})
		return
	}

	posts, total, err := h.Service.GetApprovedPosts(page, limit)
	if err != nil {
		h.log.Error("failed to get approved posts", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get approved posts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"posts": posts,
		"total": total,
	})
}
