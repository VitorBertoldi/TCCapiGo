package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"tccapi-go/services"

	"github.com/gin-gonic/gin"
)

type PayrollHandler struct {
	calculator *services.PayrollCalculator
}

func NewPayrollHandler() *PayrollHandler {
	return &PayrollHandler{
		calculator: services.NewPayrollCalculator(),
	}
}

func (h *PayrollHandler) ProcessStressFake(c *gin.Context) {
	startTime := time.Now()
	
	// Obter parâmetros da query string
	period := c.DefaultQuery("period", "2025-08")
	countStr := c.DefaultQuery("count", "1000")
	
	// Converter count para int
	count, err := strconv.Atoi(countStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid count parameter",
		})
		return
	}
	
	// Validar limites
	if count <= 0 || count > 100000 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Count must be between 1 and 100000",
		})
		return
	}
	
	// Processar folha de pagamento
	employees := h.calculator.ProcessPayrolls(period, count)
	
	// Calcular tempo de processamento
	duration := time.Since(startTime)
	
	// Log do processamento
	log.Printf("✅ Processed %d employees in %.2fs", count, duration.Seconds())
	
	// Retornar resposta JSON
	c.JSON(http.StatusOK, employees)
}
