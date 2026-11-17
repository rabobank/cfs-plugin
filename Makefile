BINARY=cfs-plugin

all: clean tests linux darwin windows apple

clean:
	go clean
	if [ -f ./target/linux_amd64/${BINARY} ] ; then rm ./target/linux_amd64/${BINARY} ; fi
	if [ -f ./target/darwin_amd64/${BINARY} ] ; then rm ./target/darwin_amd64/${BINARY} ; fi
	if [ -f ./target/darwin_arm64/${BINARY} ] ; then rm ./target/darwin_arm64/${BINARY} ; fi
	if [ -f ./target/windows_amd64/${BINARY} ] ; then rm ./target/windows_amd64/${BINARY} ; fi

deps:
	go get -v ./...

tests: deps
	go test ./...

linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ./target/linux_amd64/${BINARY} .

darwin:
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o ./target/darwin_amd64/${BINARY} .

windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o ./target/windows_amd64/${BINARY} .

apple:
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o ./target/darwin_arm64/${BINARY} .

local-deploy: apple
	cf install-plugin ./target/darwin_arm64/${BINARY} -f