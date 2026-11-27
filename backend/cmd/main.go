package main

import (
	"github.com/abde1khaliq/aero/config"
	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	config.Load()
}
