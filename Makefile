demo:
	go run . demo

serve:
	go run . serve

test:
	go vet ./...
	go test ./...

grafico:
	go run . grafico

assets:
	python3 tools/gerar_assets.py

build:
	go build -o validadorbr .
