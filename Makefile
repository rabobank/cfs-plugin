BINARY=cfs-plugin
# VERSION_TAG=`git describe 2>/dev/null | cut -f 1 -d '-' 2>/dev/null`
$(eval VERSION_TAG = $(shell git describe 2>/dev/null | cut -f 1 -d '-' 2>/dev/null))

# If no git tag is set, fallback to 'DEVELOPMENT'
ifeq ($(strip ${VERSION_TAG}),)
  VERSION_TAG := "DEVELOPMENT"
endif

COMMIT_HASH=$(git rev-parse --short=8 HEAD 2>/dev/null)
BUILD_TIME=$(date +%FT%T%z`)
LDFLAGS=-ldflags "-d -s -w \
	-X dev.azure.com/raboweb/panzer/_git/csf-plugin/conf.CommitHash=${COMMIT_HASH} \
	-X dev.azure.com/raboweb/panzer/_git/csf-plugin/conf.BuildTime=${BUILD_TIME} \
	-X dev.azure.com/raboweb/panzer/_git/csf-plugin/conf.VersionTag=${VERSION_TAG}"

all: build linux darwin windows

clean:
	go clean
	if [ -f ${BINARY} ] ; then rm ${BINARY} ; fi

release: clean linux darwin windows

install:
	go install ${LDFLAGS}

build:
	if [ -f ${BINARY} ] ; then rm ${BINARY} ; fi
	go get -v ./... && go build -o ./target/linux_amd64/${BINARY} ${LDFLAGS} .

linux:
	CGO_ENABLED=0 go get -v ./... && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -a -installsuffix cgo -o ./target/linux_amd64/${BINARY} .

darwin:
	go get -v ./... && GOOS=darwin GOARCH=amd64 go build -o ./target/darwin_amd64/${BINARY} .
	cf install-plugin ./target/darwin_amd64/cfs-plugin -f

windows:
	go get -v ./... && GOOS=windows GOARCH=amd64 go build -o ./target/windows_amd64/${BINARY} ${LDFLAGS} .
