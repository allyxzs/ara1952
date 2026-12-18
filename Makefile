.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1952-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1952 demo
grafico:
	./bin/ara1952 grafico assets/grafico.svg
serve:
	./bin/ara1952 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1952 grafico /tmp/ara1952-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1952-grafico-check.svg
	./bin/ara1952 demo > /dev/null
	./bin/ara1952 menu exemplo/menu.json > /dev/null
clean:
	rm -f bin/.ara1952-bin
