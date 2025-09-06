.PHONY: test test-unit test-integration test-all docker-test-up docker-test-down

# Testes unitários (rápidos)
test-unit:
	go test ./... -short

# Testes de integração
test-integration:
	go test -tags=integration ./integration/... -v

# Todos os testes
test-all: test-unit test-integration

# Subir banco de teste
docker-test-up:
	docker-compose -f docker-compose.test.yml up -d
	@echo "Aguardando PostgreSQL ficar pronto..."
	@until docker exec postgres-test pg_isready -U test_user -d test_db; do \
		sleep 1; \
	done
	@echo "PostgreSQL pronto!"

# Derrubar banco de teste  
docker-test-down:
	docker-compose -f docker-compose.test.yml down -v

# Teste completo com Docker
test: docker-test-up test-all docker-test-down