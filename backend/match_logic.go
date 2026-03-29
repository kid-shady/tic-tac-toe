package main

import (
    "context"
    "encoding/json"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) checkWinner(board []int) int {
    // 1. All possible winning lines
    wins := [8][3]int{
        {0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // Rows
        {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // Columns
        {0, 4, 8}, {2, 4, 6},             // Diagonals
    }

    // 2. See if any line has the same Mark (1 or 2)
    for _, w := range wins {
        if board[w[0]] != 0 && board[w[0]] == board[w[1]] && board[w[0]] == board[w[2]] {
            return board[w[0]] // Return 1 for X win, 2 for O win
        }
    }

    // 3. Is it a draw? Check if any space is still empty (0)
    for _, cell := range board {
        if cell == 0 { return 0 } // Game is still ongoing
    }

    return 3 // Draw!
}

type PlayerStats struct {
    Wins      int64 `json:"wins"`
    Losses    int64 `json:"losses"`
    Draws     int64 `json:"draws"`
    Streak    int64 `json:"streak"`
    MaxStreak int64 `json:"max_streak"`
}

func (m *TicTacToeMatch) recordMatchResult(ctx context.Context, nk runtime.NakamaModule, userID, username, result string) {
    if userID == "" { return } // Safety

    // 1. Read existing
    reads := []*runtime.StorageRead{{Collection: "player_stats", Key: "tictactoe", UserID: userID}}
    var stats PlayerStats
    if records, err := nk.StorageRead(ctx, reads); err == nil && len(records) > 0 {
        _ = json.Unmarshal([]byte(records[0].Value), &stats)
    }

    // 2. Update
    if result == "win" {
        stats.Wins++
        stats.Streak++
        if stats.Streak > stats.MaxStreak { stats.MaxStreak = stats.Streak }
    } else if result == "loss" {
        stats.Losses++
        stats.Streak = 0
    } else if result == "draw" {
        stats.Draws++
        stats.Streak = 0
    }

    // 3. Write
    bytes, _ := json.Marshal(stats)
    writes := []*runtime.StorageWrite{{
        Collection: "player_stats", Key: "tictactoe", UserID: userID, 
        Value: string(bytes), PermissionRead: 2, PermissionWrite: 1,
    }}
    nk.StorageWrite(ctx, writes)

    // 4. Update Ranking System (Operator: 'set')
    nk.LeaderboardRecordWrite(ctx, "tic-tac-toe-stats", userID, username, stats.Wins, stats.MaxStreak, map[string]interface{}{
        "losses": stats.Losses,
        "draws": stats.Draws,
        "current_streak": stats.Streak,
    }, nil)
}
