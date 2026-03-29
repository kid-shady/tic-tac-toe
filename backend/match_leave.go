

package main

import (
    "context"
    "database/sql"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) MatchLeave(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, presences []runtime.Presence) interface{} {
    s := state.(*MatchState)

    for _, p := range presences {
        sessionID := p.GetSessionId()

        // 1. Remove them from our registry
        delete(s.Presences, sessionID)

        // 2. Clear their role if they leave
        if s.PlayerX == sessionID {
            lostUserID := s.PlayerXUserID
            lostUserName := s.PlayerXName
            
            s.PlayerX = ""
            s.PlayerXName = ""
            s.PlayerXUserID = ""
            if s.Winner == 0 && s.PlayerO != "" && lostUserID != "" {
                s.Winner = 4 // Disconnection
                m.recordMatchResult(ctx, nk, s.PlayerOUserID, s.PlayerOName, "win")
                m.recordMatchResult(ctx, nk, lostUserID, lostUserName, "loss")
            }
            logger.Info("Player X left: %v", sessionID)
        } else if s.PlayerO == sessionID {
            lostUserID := s.PlayerOUserID
            lostUserName := s.PlayerOName
            
            s.PlayerO = ""
            s.PlayerOName = ""
            s.PlayerOUserID = ""
            if s.Winner == 0 && s.PlayerX != "" && lostUserID != "" {
                s.Winner = 4 // Disconnection
                m.recordMatchResult(ctx, nk, s.PlayerXUserID, s.PlayerXName, "win")
                m.recordMatchResult(ctx, nk, lostUserID, lostUserName, "loss")
            }
            logger.Info("Player O left: %v", sessionID)
        }
    }

    // Broadcast that a player left so the remaining player knows
    m.broadcastState(dispatcher, s)

    if s.Winner != 0 || len(s.Presences) == 0 {
        return nil // Destroy the match when empty or when someone disconnected!
    }

    return s
}
