.PHONY: up down switch logs ps load curl install-wrk

MODE ?= round-robin # Load-balancing mode: round-robin | least-conn | ip-hash
COMPOSE = docker compose -f config/compose.yaml -f config/nginx.$(MODE).yaml

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down --volumes

switch: # Swap only nginx to another mode: make switch MODE=least-conn
	$(COMPOSE) up -d --force-recreate nginx

logs:
	$(COMPOSE) logs -f nginx

ps:
	$(COMPOSE) ps

curl: # 9 sequential requests from the host; prints which instance answered each
	@for i in $$(seq 1 9); do curl -s localhost:8080/ | jq -r .instance; done

# CONNECTIONS must be >= THREADS: wrk splits connections evenly across threads.
DURATION ?= 30s
CONNECTIONS ?= 20
THREADS ?= 2

# Load test from the host through the published port 
# wrk load test: make load DURATION=1m CONNECTIONS=50 THREADS=4
load: install-wrk
	wrk -t$(THREADS) -c$(CONNECTIONS) -d$(DURATION) --latency http://localhost:8080/

# https://github.com/wg/wrk
install-wrk:
	sudo apt-get install -y wrk