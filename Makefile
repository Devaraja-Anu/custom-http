MAIN := ./cmd/tcplistener
HOST := localhost
PORT := 42069

#run code
run:
	go run $(MAIN)

run-log:
	go run $(MAIN) | tee tcp.txt

# Target to check if the port is open
check-port:
	@if (echo > /dev/tcp/$(HOST)/$(PORT)) >/dev/null 2>&1; then \
		echo "Success: $(HOST):$(PORT) is reachable."; \
	else \
		echo "Failure: $(HOST):$(PORT) is not reachable."; \
		exit 1; \
	fi