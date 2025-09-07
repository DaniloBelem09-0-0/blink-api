package main

import (
	"log"
	"os"

	"github.com/DaniloBelem09/blink-gateway-payment/internal/api"
	"github.com/DaniloBelem09/blink-gateway-payment/internal/db"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/DaniloBelem09/blink-gateway-payment/docs" 
)

// @title Blink Payment Gateway API
// @version 1.0
// @description This is a sample server for a payment gateway.
// @host localhost:8080
// @BasePath /
// @schemes http

func main() {
    // Ler variáveis de ambiente
    postgresDSN := os.Getenv("POSTGRES_DSN")
    redisAddr := os.Getenv("REDIS_ADDR")

    pg, err := db.ConnectPostgres(postgresDSN)
    if err != nil {
        log.Fatalf("Erro ao conectar no PostgreSQL: %v", err)
    }
    log.Println("Conectado ao PostgreSQL")

    rdb := db.ConnectRedis(redisAddr)
    log.Println("Conectado ao Redis", rdb)

    r := gin.Default()

    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok"})
    })

    api.RegisterPaymentRoutes(r, pg)

	// Adiciona a rota para servir a documentação do Swagger UI
	docs.SwaggerInfo.BasePath = "/"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    r.Run(":8080")

}
