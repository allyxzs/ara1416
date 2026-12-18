.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1416-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1416 demo
grafico:
	./bin/ara1416 grafico assets/grafico.svg
serve:
	./bin/ara1416 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1416 grafico /tmp/ara1416-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1416-grafico-check.svg
	./bin/ara1416 demo > /dev/null
	./bin/ara1416 monitor exemplo/leituras.json > /dev/null
clean:
	rm -f bin/.ara1416-bin
