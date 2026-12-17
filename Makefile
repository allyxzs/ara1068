.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1068-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1068 demo
grafico:
	./bin/ara1068 grafico assets/grafico.svg
serve:
	./bin/ara1068 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1068 grafico /tmp/ara1068-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1068-grafico-check.svg
	./bin/ara1068 demo > /dev/null
	./bin/ara1068 assess exemplo/linhas.json > /dev/null
clean:
	rm -f bin/.ara1068-bin
