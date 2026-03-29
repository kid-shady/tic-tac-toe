package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) MatchLoop(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, messages []runtime.MatchData) interface{} {
    s := state.(*MatchState)

    for _, msg := range messages {
        if msg.GetOpCode() == OpCodeMove {
            if s.Winner != 0 {
                continue // Match already decided!
            }

            // A. Who is clicking?
            isX := msg.GetSessionId() == s.PlayerX
            isO := msg.GetSessionId() == s.PlayerO

            // B. Is it their turn?
            if (s.Turn == 1 && !isX) || (s.Turn == 2 && !isO) {
                continue // Not your turn! Ignore the click.
            }

            // C. Which square did they click?
            var move struct {
                Index int `json:"index"`
            }
            if err := json.Unmarshal(msg.GetData(), &move); err != nil {
                continue
            }

            // D. Is the square empty and within range?
            if move.Index >= 0 && move.Index < 9 && s.Board[move.Index] == 0 {
                s.Board[move.Index] = s.Turn // Mark the spot!

                // E. Identify winner or draw
                s.Winner = m.checkWinner(s.Board)

                if s.Winner == 1 {
                    m.recordMatchResult(ctx, nk, s.PlayerXUserID, s.PlayerXName, "win")
                    m.recordMatchResult(ctx, nk, s.PlayerOUserID, s.PlayerOName, "loss")
                } else if s.Winner == 2 {
                    m.recordMatchResult(ctx, nk, s.PlayerOUserID, s.PlayerOName, "win")
                    m.recordMatchResult(ctx, nk, s.PlayerXUserID, s.PlayerXName, "loss")
                } else if s.Winner == 3 {
                    m.recordMatchResult(ctx, nk, s.PlayerXUserID, s.PlayerXName, "draw")
                    m.recordMatchResult(ctx, nk, s.PlayerOUserID, s.PlayerOName, "draw")
                }

                // F. Switch the turn! (If it was 1, be 2. and vice-versa)
                if s.Turn == 1 {
                    s.Turn = 2
                } else {
                    s.Turn = 1
                }

                // G. Log the board for debugging
                logger.Info("Board: %v | winner: %v", s.Board, s.Winner)

                // H. Finally, tell everyone the board has changed!
                m.broadcastState(dispatcher, s)

                if s.Winner != 0 {
                    return nil // Terminate match so it's wiped from MatchList explicitly!
                }
            }
        }
    }

    return s
}
