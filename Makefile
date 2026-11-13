default: build

test:
	go test ./...

build:
	go build -o bin/yatas-outscale

update:
	go get -u
	go mod tidy

install: build
	mkdir -p ~/.yatas.d/plugins/github.com/padok-team/yatas-outscale/local/
	mv ./bin/yatas-outscale ~/.yatas.d/plugins/github.com/padok-team/yatas-outscale/local/

release: test
	npm run release
	git push --follow-tags origin main