package app

import (
	"context"
	"fmt"
	"log"

	"github.com/labstack/echo/v4"

	cfg "github.com/dominhnghiem/selfstudy-project/backend/internal/config"
	"github.com/dominhnghiem/selfstudy-project/backend/internal/database"
	httpx "github.com/dominhnghiem/selfstudy-project/backend/internal/http"

	cat "github.com/dominhnghiem/selfstudy-project/backend/internal/domain/category"
	cmt "github.com/dominhnghiem/selfstudy-project/backend/internal/domain/comment"
	pst "github.com/dominhnghiem/selfstudy-project/backend/internal/domain/post"
	usr "github.com/dominhnghiem/selfstudy-project/backend/internal/domain/user"
)

type Server struct {
	e    *echo.Echo
	port int
}

func NewServer() *Server {
	cfg := cfg.Load()
	db := database.Connect(cfg.DBURL)

	if sqlDB, err := db.DB(); err != nil {
		log.Fatal(err)
	} else if err := sqlDB.Ping(); err != nil {
		log.Fatalf("DB ping failed: %v", err)
	}

	// wire gọn: repo -> service -> handler
	userH := usr.NewHandler(usr.NewService(usr.NewRepository(db)))
	postH := pst.NewHandler(pst.NewService(pst.NewRepository(db)))
	catH := cat.NewHandler(cat.NewService(cat.NewRepository(db)))
	cmtH := cmt.NewHandler(cmt.NewService(cmt.NewRepository(db)))

	e := echo.New()
	httpx.RegisterRoutes(e, userH, postH, catH, cmtH)

	return &Server{e: e, port: cfg.HTTPPort}
}

func (s *Server) Start() error {
	return s.e.Start(fmt.Sprintf(":%d", s.port))
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.e.Shutdown(ctx)
}
