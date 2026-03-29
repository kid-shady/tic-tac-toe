package main

import (
    "encoding/json"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) broadcastState(dispatcher runtime.MatchDispatcher, s *MatchState) {
    // 1. Turn our Go 'state' into a JSON string
    data, _ := json.Marshal(s)

    // 2. Shout it to absolutely everyone in the room!
    // OpCodeUpdate = 2 (what we defined in main.go)
    dispatcher.BroadcastMessage(OpCodeUpdate, data, nil, nil, true)
}
