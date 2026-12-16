.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara283-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara283 demo

grafico:
	./bin/ara283 grafico assets/grafico.svg

serve:
	./bin/ara283 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara283 grafico /tmp/ara283-grafico-check.svg
	diff assets/grafico.svg /tmp/ara283-grafico-check.svg
	./bin/ara283 demo > /dev/null
	./bin/ara283 checar exemplo/comunidade.json > /dev/null

clean:
	rm -f bin/.ara283-bin
