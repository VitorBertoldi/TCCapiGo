# TCC API Go

API REST em Go para comparação de desempenho de linguagens (TCC).

## 🎯 Objetivo

Simular o processamento da folha de pagamento em memória, sem acessar banco de dados, para medir CPU, memória e tempo de resposta via Cloud Run.

## 📁 Estrutura do Projeto

```
tccapi-go/
├── go.mod                      # Dependências do projeto
├── go.sum                      # Checksums das dependências
├── main.go                     # Servidor principal
├── handlers/
│   └── payroll_handler.go      # Handler do endpoint REST
├── services/
│   └── payroll_calculator.go   # Lógica de cálculo da folha
├── Dockerfile                  # Container para Cloud Run
└── README.md                   # Este arquivo
```

## 🚀 Como Executar

### Localmente

```bash
# Instalar dependências
go mod tidy

# Executar servidor
go run main.go
```

O servidor estará disponível em `http://localhost:8080`

### Endpoints

- **Health Check**: `GET /health`
- **Processamento de Folha**: `GET /payrolls/stress/fake`

### Parâmetros do Endpoint Principal

- `period` (string, default: "2025-08"): Período da folha
- `count` (int, default: 1000): Número de funcionários a processar

### Exemplo de Uso

```bash
# Processar 1000 funcionários
curl "http://localhost:8080/payrolls/stress/fake?count=1000&period=2025-08"

# Processar 5000 funcionários
curl "http://localhost:8080/payrolls/stress/fake?count=5000&period=2025-08"
```

## 🧮 Lógica de Cálculo

### Salário Bruto
```
salário_bruto = salário_base + (horas_extras * salário_base/160 * 1.5) + bônus - descontos
```

### INSS (Progressivo)
- ≤ R$ 1.412,00 → 7,5%
- ≤ R$ 2.666,68 → 9%
- ≤ R$ 4.000,03 → 12%
- > R$ 4.000,03 → 14%

### IRRF (Progressivo)
Base de cálculo: `salário_bruto - inss - (dependentes * 189,59)`

- ≤ R$ 2.112,00 → 0%
- ≤ R$ 2.826,65 → 7,5% - R$ 158,40
- ≤ R$ 3.751,05 → 15% - R$ 370,40
- ≤ R$ 4.664,68 → 22,5% - R$ 651,73
- > R$ 4.664,68 → 27,5% - R$ 884,96

### Salário Líquido
```
salário_líquido = salário_bruto - inss - irrf
```

## 📊 Exemplo de Resposta

```json
[
  {
    "employeeId": 1,
    "period": "2025-08",
    "grossSalary": 3850.50,
    "inss": 462.06,
    "incomeTax": 148.20,
    "netSalary": 3240.24
  }
]
```

## 🐳 Docker

### Build da Imagem

```bash
docker build -t tccapi-go .
```

### Executar Container

```bash
docker run -p 8080:8080 tccapi-go
```

## ☁️ Deploy no Google Cloud Run

```bash
# Build e push para Container Registry
gcloud builds submit --tag gcr.io/[PROJECT-ID]/tccapi-go

# Deploy no Cloud Run
gcloud run deploy tccapi-go \
  --image gcr.io/[PROJECT-ID]/tccapi-go \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

## 📈 Performance

- **Processamento de 1000 funcionários**: ~1ms
- **Memória**: Baixo consumo (processamento em memória)
- **CPU**: Otimizado para alta concorrência

## 🔧 Dependências

- `github.com/gin-gonic/gin`: Framework web HTTP
- `math`: Cálculos matemáticos
- `time`: Medição de tempo de processamento

## 📝 Logs

O servidor gera logs informativos:

```
🚀 Server starting on port 8080
📊 Payroll stress endpoint: GET /payrolls/stress/fake?count=1000&period=2025-08
✅ Processed 1000 employees in 0.00s
```

## 🎯 Comparação com Outras Linguagens

Este projeto faz parte de um estudo comparativo de desempenho entre:

- **Go** (este projeto)
- Java (Spring Boot)
- Node.js (Express)
- Python (FastAPI)

Todos implementam a mesma lógica de negócio para garantir comparação justa.
