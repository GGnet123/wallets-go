setup:
	@if [ ! -f config.json ]; then \
		cp config.example.json config.json; \
		echo ""; \
		echo "config.json created from config.example.json."; \
		echo "Open it and set your mnemonic, then run 'make setup' again."; \
		echo ""; \
		exit 1; \
	fi
	docker compose up -d --build

app-refresh:
	docker compose down
	docker compose up -d --build