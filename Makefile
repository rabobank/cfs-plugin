BINARY=cfs-plugin
# VERSION_TAG=`git describe 2>/dev/null | cut -f 1 -d '-' 2>/dev/null`
$(eval VERSION_TAG = $(shell git describe 2>/dev/null | cut -f 1 -d '-' 2>/dev/null))

# If no git tag is set, fallback to 'DEVELOPMENT'
ifeq ($(strip ${VERSION_TAG}),)
  VERSION_TAG := "DEVELOPMENT"
endif

COMMIT_HASH=$(git rev-parse --short=8 HEAD 2>/dev/null)
BUILD_TIME=$(date +%FT%T%z`)

all: linux darwin windows

clean:
	go clean
	rm -fr target

release: clean linux darwin windows

install:
	go install

linux:
	CGO_ENABLED=0 go get -v ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -a -installsuffix cgo -o ./target/linux_amd64/${BINARY}_linux .

darwin:
	go get -v ./... && GOOS=darwin GOARCH=amd64 go build -o ./target/darwin_amd64/${BINARY}_macos .
#	cf install-plugin ./target/darwin_amd64/cfs-plugin -f

windows:
	go get -v ./... && GOOS=windows GOARCH=amd64 go build -o ./target/windows_amd64/${BINARY}_windows .
