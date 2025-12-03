package user

import (
	"fmt"
	"net/http"

	"github.com/CallMeWasabi/go-clean-template/internal/services/user"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/servererr"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/serverres"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	Store(c *gin.Context)
	Fetch(c *gin.Context)
	GetByID(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type handler struct {
	userService user.Service
}

func NewHandler(
	userService user.Service,
) Handler {
	return &handler{
		userService: userService,
	}
}

func (h *handler) Store(c *gin.Context) {
	var input StoreRequest
	if err := c.ShouldBind(&input); err != nil {
		c.Error(servererr.NewBadRequest(fmt.Sprintf("failed to binding request: %v", err)))
		return
	}

	userID, err := h.userService.Store(c, input.ToDomain())
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, serverres.BuildResponse(gin.H{"userId": userID}, "store a new user successfully"))
}

func (h *handler) Fetch(c *gin.Context) {
	panic("unimplemented")
}

func (h *handler) GetByID(c *gin.Context) {
	panic("unimplemented")
}

func (h *handler) Update(c *gin.Context) {
	panic("unimplemented")
}

func (h *handler) Delete(c *gin.Context) {
	panic("unimplemented")
}
