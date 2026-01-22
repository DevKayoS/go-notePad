package controllers

import (
	"context"
	"net/http"

	"github.com/DevKayoS/go-notePad/internal/errors"
	"github.com/DevKayoS/go-notePad/internal/services"
	"github.com/DevKayoS/go-notePad/internal/store/pgstore"
	"github.com/gin-gonic/gin"
)

type NoteService interface {
	Create(ctx context.Context, body services.NoteCreateRequest) error
	List(ctx context.Context) ([]pgstore.Notepad, error)
}

type NoteController struct {
	service NoteService
}

func NewNoteController(service NoteService) *NoteController {
	return &NoteController{service}
}

func (nc *NoteController) Create(ctx *gin.Context) {
	var req services.NoteCreateRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(errors.Internal("invalid request body", err))
		return
	}

	data := services.NoteCreateRequest{
		Title:   req.Title,
		Content: req.Content,
	}

	err := nc.service.Create(ctx, data)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"status": true,
		"code":   http.StatusCreated,
		"msg":    "Note created successfully",
	})
}

func (nc *NoteController) List(ctx *gin.Context) {
	notes, err := nc.service.List(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": true,
		"code":   http.StatusOK,
		"msg":    "Notes were listed successfully",
		"data":   notes,
	})
}
