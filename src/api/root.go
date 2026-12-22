package api

import (
	"jakegodsall/ktree/src/api/dto"
	"jakegodsall/ktree/src/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	trees service.KTreeService
}

func NewServer(trees service.KTreeService) *gin.Engine {
	s := &Server{trees: trees}
	r := gin.Default()

	r.GET("/trees", s.getTrees)
	return r
}

func (s *Server) getTrees(c *gin.Context) {
	summaries, err := s.trees.GetAllSummaries(c.Request.Context())

	if err != nil {
		panic(err)
	}

	responses := make([]dto.KTreeResponse, len(summaries))

	for i, s := range summaries {
		responses[i] = dto.ToTreeResponse(s)
	}

	c.JSON(http.StatusOK, responses)
}
