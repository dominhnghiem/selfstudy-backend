package post

import (
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc       Service
	validator *validator.Validate
}

func NewHandler(s Service) *Handler { return &Handler{svc: s, validator: validator.New()} }

func (h *Handler) Create(c echo.Context) error {
	var req CreateReq
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, errResp("invalid body")) }
	if err := h.validator.Struct(req); err != nil { return c.JSON(http.StatusBadRequest, errResp(err.Error())) }

	p, err := h.svc.Create(req.Title, req.Content, req.UserID, req.CategoryID)
	if err != nil { return c.JSON(http.StatusBadRequest, errResp(err.Error())) }
	return c.JSON(http.StatusCreated, toRes(p))
}

func (h *Handler) Get(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	p, err := h.svc.Get(uint(id))
	if err != nil { return c.JSON(http.StatusNotFound, errResp("not found")) }
	return c.JSON(http.StatusOK, toRes(p))
}

func (h *Handler) List(c echo.Context) error {
	ps, err := h.svc.List()
	if err != nil { return c.JSON(http.StatusInternalServerError, errResp(err.Error())) }
	out := make([]PostRes, 0, len(ps))
	for _, p := range ps { out = append(out, toRes(&p)) }
	return c.JSON(http.StatusOK, out)
}

func (h *Handler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var req UpdateReq
	if err := c.Bind(&req); err != nil { return c.JSON(http.StatusBadRequest, errResp("invalid body")) }
	if err := h.validator.Struct(req); err != nil { return c.JSON(http.StatusBadRequest, errResp(err.Error())) }

	p, err := h.svc.Update(uint(id), req.Title, req.Content, req.UserID, req.CategoryID)
	if err != nil { return c.JSON(http.StatusBadRequest, errResp(err.Error())) }
	return c.JSON(http.StatusOK, toRes(p))
}

func (h *Handler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(uint(id)); err != nil { return c.JSON(http.StatusInternalServerError, errResp(err.Error())) }
	return c.NoContent(http.StatusNoContent)
}

func errResp(msg string) map[string]string { return map[string]string{"error": msg} }
