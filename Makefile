 .PHONY: day1 test


day1:
	go -C ./cmd/day01 run .

test:
	go test ./...