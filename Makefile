.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara703-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara703 demo

grafico:
	./bin/ara703 grafico assets/grafico.svg

serve:
	./bin/ara703 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara703 grafico /tmp/ara703-grafico-check.svg
	diff assets/grafico.svg /tmp/ara703-grafico-check.svg
	./bin/ara703 demo > /dev/null

clean:
	rm -f bin/.ara703-bin
