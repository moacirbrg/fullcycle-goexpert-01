PORT ?= 8080

.PHONY: server client help

help: ## Mostra esta mensagem de ajuda
	@echo ""
	@echo "Uso: make [comando] [PORT=porta]"
	@echo ""
	@echo "Comandos:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-10s %s\n", $$1, $$2}'
	@echo ""
	@echo "Variáveis:"
	@echo "  PORT       Porta do servidor (padrão: 8080)"
	@echo ""
	@echo "Exemplos:"
	@echo "  make server              Inicia o servidor na porta 8080"
	@echo "  make client              Executa o cliente conectando na porta 8080"
	@echo "  make server PORT=9090    Inicia o servidor na porta 9090"
	@echo "  make client PORT=9090    Executa o cliente conectando na porta 9090"
	@echo ""

server: ## Inicia o servidor HTTP
	cd server && SERVER_PORT=$(PORT) go run .

client: ## Executa o cliente e salva a cotação em cotacao.txt
	cd client && SERVER_PORT=$(PORT) go run .
