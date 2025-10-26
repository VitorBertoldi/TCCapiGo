package main

import (
	"log"
	"os"

	"tccapi-go/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Configurar modo do Gin (production para Cloud Run)
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Criar instância do Gin
	r := gin.Default()

	// Middleware para CORS (útil para testes)
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "tccapi-go",
		})
	})

	// Criar handler da folha de pagamento
	payrollHandler := handlers.NewPayrollHandler()

	// Definir rotas
	payrollGroup := r.Group("/payrolls")
	{
		payrollGroup.GET("/stress/fake", payrollHandler.ProcessStressFake)
	}

	// Obter porta do ambiente ou usar padrão
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📊 Payroll stress endpoint: GET /payrolls/stress/fake?count=1000&period=2025-08")
	
	// Iniciar servidor
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
