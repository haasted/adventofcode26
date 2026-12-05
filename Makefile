 .PHONY: test

day%:
	@cmd=$$(printf './cmd/day%02d' '$*'); \
	if [ ! -d "$$cmd" ]; then \
		echo "Day $* is not implemented (yet?)."; \
		exit 0; \
	fi; \
	go -C "$$cmd" run .

test%:
	@cmd=$$(printf './cmd/day%02d' '$*'); \
	if [ ! -d "$$cmd" ]; then \
		echo "Day $* is not implemented (yet?)."; \
		exit 0; \
	fi; \
	go -C "$$cmd" test -v .

test:
	go test -v ./...
