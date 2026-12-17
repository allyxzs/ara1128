.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1128-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1128 demo
grafico:
	./bin/ara1128 grafico assets/grafico.svg
serve:
	./bin/ara1128 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1128 grafico /tmp/ara1128-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1128-grafico-check.svg
	./bin/ara1128 demo > /dev/null
	./bin/ara1128 support exemplo/apoio.json > /dev/null
clean:
	rm -f bin/.ara1128-bin
