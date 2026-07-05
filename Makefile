MAIN := ./cmd/tcplistener
HOST := localhost
PORT := 42069
BASE_URL := http://localhost:42089


# Default help message
.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

#run code
run:
	go run $(MAIN)

run-log:
	go run $(MAIN) | tee rawget.http
#curl commands

cget: ## Fetch data (Usage: make get path=/users)
	curl $(BASE_URL)$(path) | jq .

.PHONY: post
post: ## Post data (Usage: make post path=/users data='{"name":"go"}')
	curl -X POST $(BASE_URL)$(path) \
		-H "Content-Type: application/json" \
		-d '$(data)' | jq .


# Target to check if the port is open
check-port:
	@if (echo > /dev/tcp/$(HOST)/$(PORT)) >/dev/null 2>&1; then \
		echo "Success: $(HOST):$(PORT) is reachable."; \
	else \
		echo "Failure: $(HOST):$(PORT) is not reachable."; \
		exit 1; \
	fi