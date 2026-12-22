package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Run(addr string) error {
	r := gin.Default()

	r.GET("trees", getTrees)
	
	srv := &http.Server{
		Addr: addr,
		Handler: r,
	}

	if err := srv.ListenAndServe(); err != nil {
		return err
	}

	return nil
}

func getTrees(c *gin.Context) {
	
}