.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1740-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1740 demo
grafico:
	./bin/ara1740 grafico assets/grafico.svg
serve:
	./bin/ara1740 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1740 grafico /tmp/ara1740-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1740-grafico-check.svg
	./bin/ara1740 demo > /dev/null
	./bin/ara1740 plan exemplo/treino.json > /dev/null
clean:
	rm -f bin/.ara1740-bin
