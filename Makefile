.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara559-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara559 demo

grafico:
	./bin/ara559 grafico assets/grafico.svg

serve:
	./bin/ara559 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara559 grafico /tmp/ara559-grafico-check.svg
	diff assets/grafico.svg /tmp/ara559-grafico-check.svg
	./bin/ara559 demo > /dev/null
	./bin/ara559 analisar exemplo/petshop.json > /dev/null

clean:
	rm -f bin/.ara559-bin
