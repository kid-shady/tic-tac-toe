package main
import (
    "context"
    "database/sql"
    "github.com/heroiclabs/nakama-common/runtime"
)


func (m *TicTacToeMatch) MatchJoinAttempt(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, presence runtime.Presence, metadata map[string]string) (interface{}, bool, string) {
    // 1. Convert the 'generic' state back into our TicTacToe state
    s := state.(*MatchState)
    // 2. Are there already 2 people?
    if len(s.Presences) >= 2 {
        return s, false, "Match is full!" // REJECT
    }
    // 3. Otherwise, let them in!
    return s, true, "" // ACCEPT
}