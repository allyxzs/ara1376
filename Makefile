.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1376-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1376 demo
grafico:
	./bin/ara1376 grafico assets/grafico.svg
serve:
	./bin/ara1376 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1376 grafico /tmp/ara1376-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1376-grafico-check.svg
	./bin/ara1376 demo > /dev/null
	./bin/ara1376 route exemplo/dados.json > /dev/null
clean:
	rm -f bin/.ara1376-bin
