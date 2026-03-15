package handlers

import (
	"net/http"

	"example.com/ginapp/internal/models"
	"example.com/ginapp/internal/store"
	"example.com/ginapp/internal/utils"
	"example.com/ginapp/internal/logger"
	"github.com/gin-gonic/gin"

	"go.uber.org/zap"
)

// Handler holds dependencies used by HTTP handlers.
type Handler struct {
	store store.UserStore
}

// New returns a new Handler with provided store implementation.
func New(s store.UserStore) *Handler {
	return &Handler{store: s}
}

// Ping simple health check
func (h *Handler) Ping(c *gin.Context) {
	utils.JSON(c, http.StatusOK, gin.H{"message": "pong"})
}

// ListUsers returns users, supports optional ?q=name filter.
func (h *Handler) ListUsers(c *gin.Context) {
	// Example: ?q=alice
	q := c.Query("q")
	users, err := h.store.GetAll(q)
	if err != nil {
		logger.Get().Error("failed to fetch users", zap.Error(err))
		utils.JSONErr(c, http.StatusInternalServerError, "failed to fetch users")
		return
	}
	logger.Get().Info("users fetched", zap.Any("users", users))
	utils.JSON(c, http.StatusOK, users)
}

// CreateUser reads JSON body and creates a user record.
func (h *Handler) CreateUser(c *gin.Context) {
	var in models.User
	if err := c.ShouldBindJSON(&in); err != nil {
		logger.Get().Error("invalid body", zap.Error(err))
		utils.JSONErr(c, http.StatusBadRequest, "invalid body")
		return
	}
	if in.ID == "" {
		logger.Get().Warn("id is required")
		utils.JSONErr(c, http.StatusBadRequest, "id is required")
		return
	}
	if err := h.store.Create(&in); err != nil {
		logger.Get().Error("failed to create user", zap.Error(err))
		utils.JSONErr(c, http.StatusInternalServerError, "failed to create user")
		return
	}
	logger.Get().Info("user created", zap.Any("user", in))
	// set cookie example
	c.SetCookie("last_created", in.ID, 3600, "/", "", false, true)
	utils.JSON(c, http.StatusCreated, in)
}

// GetUserByID demonstrates path param extraction
func (h *Handler) GetUserByID(c *gin.Context) {
	id := c.Param("id")
	u, err := h.store.GetByID(id)
	if err != nil {
		logger.Get().Error("user not found", zap.Error(err))
		utils.JSONErr(c, http.StatusNotFound, "user not found")
		return
	}
	logger.Get().Info("user fetched", zap.Any("user", u))
	utils.JSON(c, http.StatusOK, u)
}

// UpdateUser demonstrates PUT with JSON body
func (h *Handler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var in models.User
	if err := c.ShouldBindJSON(&in); err != nil {
		logger.Get().Error("invalid body", zap.Error(err))
		utils.JSONErr(c, http.StatusBadRequest, "invalid body")
		return
	}
	in.ID = id
	if err := h.store.Update(&in); err != nil {
		logger.Get().Error("failed to update user", zap.Error(err))
		utils.JSONErr(c, http.StatusInternalServerError, "failed to update user")
		return
	}
	logger.Get().Info("user updated", zap.Any("user", in))
	utils.JSON(c, http.StatusOK, in)
}

// DeleteUser deletes the user by id.
func (h *Handler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := h.store.Delete(id); err != nil {
		logger.Get().Error("user not found", zap.Error(err))
		utils.JSONErr(c, http.StatusNotFound, "user not found")
		return
	}
	logger.Get().Info("user deleted", zap.String("id", id))
	c.Status(http.StatusNoContent)
}
