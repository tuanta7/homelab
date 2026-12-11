up:
	docker compose -f ./deployment/compose.yaml up -d

down: 
	docker compose -f ./deployment/compose.yaml down --volumes

mock-up:
	cd ./mockservice & go run ./cmd/
