docker run --rm -v "$PWD:/builder" heroiclabs/nakama-pluginbuilder:3.27.0 build --buildmode=plugin -trimpath -o ./modules/tic-tac-toe.so



module tic-tac-toe-lila

go 1.24.3

require github.com/heroiclabs/nakama-common v1.37.0

require google.golang.org/protobuf v1.36.11 // indirect
