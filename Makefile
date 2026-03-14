.PHONY: help nats-up nats-down publisher subscriber tidy pre-commit-install pre-commit-uninstall pre-commit-run

help:
	@printf "Targets:\n"
	@printf "  nats-up      Start NATS via docker compose\n"
	@printf "  nats-down    Stop NATS and remove containers\n"
	@printf "  publisher    Run publisher (timer)\n"
	@printf "  subscriber   Run subscriber (durable from DURABLE=)\n"
	@printf "  tidy         Run go mod tidy\n"
	@printf "  pre-commit-install    Install pre-commit hooks\n"
	@printf "  pre-commit-uninstall  Remove pre-commit hooks\n"
	@printf "  pre-commit-run        Run pre-commit on all files\n"

nats-up:
	docker compose up -d

nats-down:
	docker compose down

publisher:
	go run ./cmd/publisher

subscriber:
	@if [ -z "$(DURABLE)" ]; then \
		printf "DURABLE is required, e.g. make subscriber DURABLE=s1\n"; \
		exit 1; \
	fi
	go run ./cmd/subscriber --durable $(DURABLE)

tidy:
	go mod tidy

pre-commit-install:
	pre-commit install

pre-commit-uninstall:
	pre-commit uninstall

pre-commit-run:
	pre-commit run --all-files
