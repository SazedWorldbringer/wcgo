OUT_DIR=./out/
# BINARY_NAME=wcgo
MAIN_PACKAGE=./cmd/wcgo/

all: build

build:
	go build -o ${OUT_DIR} $(MAIN_PACKAGE)

run:
	go run $(MAIN_PACKAGE) $(ARGS)

install: # to GOPATH/bin
	go install $(MAIN_PACKAGE)

test:
	go test ./...

clean:
	rm -rf $(OUT_DIR)

rebuild: clean build
