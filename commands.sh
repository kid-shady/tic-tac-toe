

# the need to use the docker image go version is that host uses the latest one and we need
# to use the same version as the nakama server uses

# 1. Initialize if you haven't (skip if go.mod already exists in root)
docker run --rm -v "${PWD}:/builder" -w /builder --entrypoint go heroiclabs/nakama-pluginbuilder:3.27.0  mod init tic-tac-toe
# 2. Add the correct version of nakama-common
docker run --rm -v "${PWD}:/builder" -w /builder --entrypoint go heroiclabs/nakama-pluginbuilder:3.27.0 get github.com/heroiclabs/nakama-common/runtime@v1.37.0

# 3. Synchronize versions using the official plugin-builder image
docker run --rm -v "${PWD}:/builder" -w /builder --entrypoint go heroiclabs/nakama-pluginbuilder:3.27.0 mod tidy

docker run --rm -v "${PWD}:/builder" heroiclabs/nakama-pluginbuilder:3.27.0 build --buildmode=plugin -trimpath -o ./modules/tic-tac-toe.so

