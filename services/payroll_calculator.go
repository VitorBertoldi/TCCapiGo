package services

import (
	"math"
	"math/rand"
	"time"
)

type Employee struct {
	EmployeeID   int     `json:"employeeId"`
	Period       string  `json:"period"`
	GrossSalary  float64 `json:"grossSalary"`
	INSS         float64 `json:"inss"`
	IncomeTax    float64 `json:"incomeTax"`
	NetSalary    float64 `json:"netSalary"`
}

type PayrollCalculator struct{}

func NewPayrollCalculator() *PayrollCalculator {
	return &PayrollCalculator{}
}

func (pc *PayrollCalculator) ProcessPayrolls(period string, count int) []Employee {
	employees := make([]Employee, count)
	
	for i := 0; i < count; i++ {
		employees[i] = pc.generateEmployee(i+1, period)
	}
	
	return employees
}

func (pc *PayrollCalculator) generateEmployee(id int, period string) Employee {
	// Gerar dados fictícios do funcionário
	baseSalary := pc.randomFloat(1500, 8000)
	overtimeHours := pc.randomFloat(0, 40)
	bonus := pc.randomFloat(0, 1000)
	discounts := pc.randomFloat(0, 200)
	dependents := rand.Intn(5)
	
	// Calcular salário bruto
	grossSalary := baseSalary + (overtimeHours*baseSalary/160*1.5) + bonus - discounts
	
	// Calcular INSS
	inss := pc.calculateINSS(grossSalary)
	
	// Calcular IRRF
	incomeTax := pc.calculateIRRF(grossSalary, inss, float64(dependents))
	
	// Calcular salário líquido
	netSalary := grossSalary - inss - incomeTax
	
	return Employee{
		EmployeeID:  id,
		Period:      period,
		GrossSalary: math.Round(grossSalary*100) / 100,
		INSS:        math.Round(inss*100) / 100,
		IncomeTax:   math.Round(incomeTax*100) / 100,
		NetSalary:   math.Round(netSalary*100) / 100,
	}
}

func (pc *PayrollCalculator) calculateINSS(grossSalary float64) float64 {
	if grossSalary <= 1412.00 {
		return grossSalary * 0.075
	} else if grossSalary <= 2666.68 {
		return grossSalary * 0.09
	} else if grossSalary <= 4000.03 {
		return grossSalary * 0.12
	} else {
		return grossSalary * 0.14
	}
}

func (pc *PayrollCalculator) calculateIRRF(grossSalary, inss, dependents float64) float64 {
	baseIR := grossSalary - inss - (dependents * 189.59)
	
	if baseIR <= 2112.00 {
		return 0
	} else if baseIR <= 2826.65 {
		return (baseIR * 0.075) - 158.40
	} else if baseIR <= 3751.05 {
		return (baseIR * 0.15) - 370.40
	} else if baseIR <= 4664.68 {
		return (baseIR * 0.225) - 651.73
	} else {
		return (baseIR * 0.275) - 884.96
	}
}

func (pc *PayrollCalculator) randomFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
