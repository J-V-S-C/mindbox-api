# Makefile to run the tests
# Usage:
#   make test
#   make test-down

.PHONY: test test-down

# Sobe o banco de dados de testes em background e roda a suíte de testes ignorando o cache
test:
	@echo "Subindo os containers de teste..."
	docker compose -f docker-compose.test.yml up -d
	@echo "Aguardando o banco de dados inicializar..."
	@sleep 2
	@echo "Rodando os testes..."
	go test ./test/... -v -count=1

# Derruba os containers de teste e limpa os volumes
test-down:
	@echo "Derrubando os containers de teste..."
	docker compose -f docker-compose.test.yml down -v
