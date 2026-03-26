# Desafio Go - Problema Numérico

Um programa em Go que implementa a clássica sequência FizzBuzz com lógica otimizada.

## 📋 Descrição

O programa itera de 1 a 100 e exibe:
- **"Pin"** para números divisíveis por 3
- **"Pan"** para números divisíveis por 5
- **"Pin Pan"** para números divisíveis por 15
- O próprio número para todos os outros casos

## 🚀 Otimizações Implementadas

- ✅ Consolidação de verificações de módulo em estrutura condicional if-else encadeado
- ✅ Redução do número de operações de módulo por iteração
- ✅ Agrupamento de números divisíveis por 15 em um único bloco condicional

## 🛠️ Como Executar

Certifique-se de ter o Go instalado em seu sistema.

```bash
go run main.go
```

## 📁 Estrutura do Projeto

```
desafio-go-problema-numerico/
├── main.go       # Programa principal
└── README.md     # Este arquivo
```
