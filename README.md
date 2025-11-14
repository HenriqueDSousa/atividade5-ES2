# Calculadora de Operações Matemáticas (Go)

Projeto de exemplo para a atividade de GitHub Actions.

Funcionalidades:

- `Sum(a,b)`
- `Subtract(a,b)`
- `Multiply(a,b)`
- `Divide(a,b)` (tratamento de divisão por zero)
- `Pow(a,b)`
- `Sqrt(a)` (erro para número negativo)
- `Mean([]float64)` (erro para lista vazia)

Como executar os testes localmente:

```bash
cd /home/henrique/Desktop/TPs_UFMG/ES2/atividade5-ES2
go test ./...
```

Build e executar localmente:

```bash
cd /home/henrique/Desktop/TPs_UFMG/ES2/atividade5-ES2
go build -o calc .
./calc sum 2 3
./calc div 10 2
./calc pow 2 8
./calc sqrt 16
./calc mean 1 2 3 4
```

Observação: o binário gerado (`calc`) será criado para o seu sistema operacional local. Cópias para outros OSs são feitas pelo CI na GitHub Actions.

CI:

O workflow em `./.github/workflows/ci.yml` roda os testes em Ubuntu, macOS e Windows, e nas versões Go `1.20` e `1.21`.
