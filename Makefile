.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara840-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara840 demo

grafico:
	./bin/ara840 grafico assets/grafico.svg

serve:
	./bin/ara840 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara840 grafico /tmp/ara840-grafico-check.svg
	diff assets/grafico.svg /tmp/ara840-grafico-check.svg
	./bin/ara840 demo > /dev/null
	./bin/ara840 plano exemplo/cena.json > /dev/null
	./bin/ara840 storyboard exemplo/cena.json /tmp/ara840-storyboard.svg

clean:
	rm -f bin/.ara840-bin
